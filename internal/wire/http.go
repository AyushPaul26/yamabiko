package wire

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/Joaopedroaquino/yamabiko/internal/tape"
)

// harmless are the headers that go to a tape. The others could be a password, so they stay out.
var harmless = []string{
	"Accept", "Allow", "Content-Type", "Last-Event-Id", "Mcp-Method", "Mcp-Name", "Mcp-Protocol-Version", "Retry-After",
}

// HTTP records what goes through an HTTP client.
type HTTP struct {
	Tape *tape.Recorder
	// Headers go with every request to Home, and never to the tape. A redirect can lead to somebody else,
	// and they are not for them.
	Headers map[string]string
	Home    string // such as https://example.com
	// Private keeps the bodies out. It is for a login, where they are secrets.
	Private bool
	Next    http.RoundTripper
}

// RoundTrip implements [http.RoundTripper].
func (h *HTTP) RoundTrip(req *http.Request) (*http.Response, error) {
	next := h.Next
	if next == nil {
		next = http.DefaultTransport
	}
	req = req.Clone(req.Context())
	if req.URL.Scheme+"://"+req.URL.Host == h.Home {
		for name, value := range h.Headers {
			req.Header.Set(name, value)
		}
	}
	asked := tape.Entry{From: tape.Client}
	if req.Body != nil {
		body, err := io.ReadAll(req.Body)
		_ = req.Body.Close()
		if err != nil {
			return nil, err
		}
		req.Body = io.NopCloser(bytes.NewReader(body))
		if !h.Private {
			asked = entry(tape.Client, body)
		}
	}
	asked.HTTP = &tape.HTTP{Method: req.Method, URL: Address(req.URL), Headers: keep(req.Header)}
	n := h.Tape.Add(asked).N

	res, err := next.RoundTrip(req)
	if err != nil {
		if req.Context().Err() == nil {
			h.Tape.Say(tape.Note, err.Error())
		}
		return nil, err
	}
	around := &tape.HTTP{Status: res.StatusCode, Headers: keep(res.Header)}
	kind, _, _ := strings.Cut(res.Header.Get("Content-Type"), ";")
	switch {
	case h.Private:
		h.Tape.Add(tape.Entry{From: tape.Server, HTTP: around})
	case kind == "text/event-stream" && res.StatusCode < 300:
		res.Body = &ear{ReadCloser: res.Body, hear: (&events{tape: h.Tape, http: around, asked: n}).feed}
	default:
		var body []byte
		res.Body = &ear{ReadCloser: res.Body, hear: func(b []byte, end bool) {
			body = append(body, b...)
			// An empty answer that is not a problem is only a receipt.
			if end && (len(body) > 0 || res.StatusCode >= 300) {
				e := entry(tape.Server, body)
				e.HTTP, e.Answers = around, n
				h.Tape.Add(e)
			}
		}}
	}
	return res, nil
}

// Address is a URL without what could be a secret.
func Address(u *url.URL) string {
	return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path}).String()
}

func keep(all http.Header) map[string]string {
	kept := map[string]string{}
	for _, name := range harmless {
		if v := all.Get(name); v != "" {
			kept[name] = v
		}
	}
	return kept
}

// ear gives what is read to hear, before the reader gets it. At the end it is called once with end.
type ear struct {
	io.ReadCloser
	hear  func(b []byte, end bool)
	ended bool
}

func (e *ear) Read(b []byte) (int, error) {
	n, err := e.ReadCloser.Read(b)
	if e.ended {
		return n, err
	}
	e.ended = err != nil
	e.hear(b[:n], e.ended)
	return n, err
}

func (e *ear) Close() error {
	if !e.ended {
		e.ended = true
		e.hear(nil, true)
	}
	return e.ReadCloser.Close()
}

// events takes the messages out of a stream of server-sent events.
type events struct {
	tape  *tape.Recorder
	http  *tape.HTTP
	asked int // the entry of the request, if it is one
	part  []byte
	data  []byte
}

func (s *events) feed(b []byte, _ bool) {
	s.part = append(s.part, b...)
	for {
		end := bytes.IndexByte(s.part, '\n')
		if end < 0 {
			return
		}
		line := bytes.TrimRight(s.part[:end], "\r")
		s.part = s.part[end+1:]
		if data, ok := bytes.CutPrefix(line, []byte("data:")); ok {
			if len(s.data) > 0 {
				s.data = append(s.data, '\n')
			}
			s.data = append(s.data, bytes.TrimPrefix(data, []byte(" "))...)
			continue
		}
		if len(line) == 0 && len(bytes.TrimSpace(s.data)) > 0 {
			e := entry(tape.Server, s.data)
			e.HTTP, e.Answers = s.http, s.asked
			s.tape.Add(e)
			s.data = nil
		}
	}
}
