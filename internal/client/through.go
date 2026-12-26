package client

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/auth"

	"github.com/Joaopedroaquino/yamabiko/internal/tape"
	"github.com/Joaopedroaquino/yamabiko/internal/wire"
)

// Through is the way to a server for a client that somebody else wrote. It writes the tape, adds the
// headers, and logs in when the server asks. The client could not do that: a login is for the address of
// the server, and the client has another one. A client that brings its own login keeps it.
func Through(ctx context.Context, address string, headers map[string]string, record *tape.Recorder, browse func(string)) (http.RoundTripper, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, errors.New("this is not an address")
	}
	plain := http.DefaultTransport.(*http.Transport).Clone()
	plain.DisableCompression = true
	next := &wire.HTTP{Tape: record, Headers: headers, Home: u.Scheme + "://" + u.Host, Next: plain}
	if browse == nil || hasLogin(headers) {
		return next, nil
	}
	handler, err := login(record, browse)
	return &guest{ctx: ctx, next: next, handler: handler}, err
}

type guest struct {
	ctx     context.Context // a login takes longer than one request, and the next one can use it
	next    http.RoundTripper
	handler auth.OAuthHandler

	mu    sync.Mutex
	login *attempt
}

type attempt struct {
	done chan struct{}
	err  error
}

// RoundTrip implements [http.RoundTripper].
func (g *guest) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Header.Get("Authorization") != "" {
		return g.next.RoundTrip(req)
	}
	var body []byte
	if req.Body != nil {
		var err error
		body, err = io.ReadAll(req.Body)
		_ = req.Body.Close()
		if err != nil {
			return nil, err
		}
	}
	used := g.token()
	res, err := g.send(req, body, used)
	if err != nil || !wantsLogin(res) {
		return res, err
	}
	if err := g.enter(req, res, used); err != nil {
		return nil, fmt.Errorf("the login did not work: %w", err)
	}
	return g.send(req, body, g.token())
}

func wantsLogin(res *http.Response) bool {
	return res.StatusCode == http.StatusUnauthorized ||
		(res.StatusCode == http.StatusForbidden && strings.Contains(res.Header.Get("WWW-Authenticate"), "insufficient_scope"))
}

func (g *guest) send(req *http.Request, body []byte, token string) (*http.Response, error) {
	req = req.Clone(req.Context())
	if req.Body != nil {
		req.Body = io.NopCloser(bytes.NewReader(body))
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return g.next.RoundTrip(req)
}

// token is empty before the first login, and when it cannot be renewed.
func (g *guest) token() string {
	source, err := g.handler.TokenSource(g.ctx)
	if err != nil || source == nil {
		return ""
	}
	t, err := source.Token()
	if err != nil {
		return ""
	}
	return t.AccessToken
}

// enter waits for a login. Many requests can need one at the same time, and the person only sees one page.
func (g *guest) enter(req *http.Request, res *http.Response, used string) error {
	g.mu.Lock()
	if g.login == nil {
		if now := g.token(); now != "" && now != used { // somebody finished it in the meantime
			g.mu.Unlock()
			return res.Body.Close()
		}
		a := &attempt{done: make(chan struct{})}
		g.login = a
		asked := req.Clone(g.ctx)
		go func() {
			a.err = g.handler.Authorize(g.ctx, asked, res)
			g.mu.Lock()
			g.login = nil
			g.mu.Unlock()
			close(a.done)
		}()
	} else {
		defer func() { _ = res.Body.Close() }()
	}
	a := g.login
	g.mu.Unlock()
	select {
	case <-a.done:
		return a.err
	case <-req.Context().Done():
		return req.Context().Err()
	}
}
