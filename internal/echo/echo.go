// Package echo is a server that says again what a tape heard.
//
// To make a server that does not exist, write its tape by hand: it is a text file.
package echo

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"strings"

	"github.com/Joaopedroaquino/yamabiko/internal/tape"
	"github.com/Joaopedroaquino/yamabiko/internal/wire"
)

// neverHeard is the code of an error for a question that is not in the tape.
const neverHeard = -32001

const (
	stateless = "2026-07-28" // the first version without a handshake
	newest    = "2025-11-25" // the last version with one
)

// Server answers from a tape.
type Server struct {
	name  string
	heard map[string][]*said // by method
}

type said struct {
	asked  any
	result json.RawMessage
	err    *tape.Error
	used   bool
}

// New reads what the server of a tape answered.
func New(h tape.Header, entries []tape.Entry) *Server {
	s := &Server{name: h.Name, heard: map[string][]*said{}}
	for _, x := range tape.Exchanges(entries) {
		s.heard[x.Asked.Method] = append(s.heard[x.Asked.Method], &said{
			asked: what(x.Asked.Params), result: x.Said.Result, err: x.Said.Error,
		})
	}
	return s
}

// what is a question without what changes every time: who asks, and the token of its progress.
func what(params json.RawMessage) any {
	d := json.NewDecoder(bytes.NewReader(params))
	d.UseNumber()
	var v any
	_ = d.Decode(&v)
	m, ok := v.(map[string]any)
	if !ok {
		return map[string]any{} // no parameters are the same as empty ones
	}
	delete(m, "_meta")
	for k, v := range m { // {"arguments":{}} is the same as nothing
		if inner, ok := v.(map[string]any); v == nil || v == "" || (ok && len(inner) == 0) {
			delete(m, k)
		}
	}
	return m
}

type response struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *tape.Error     `json:"error,omitempty"`
}

// Serve answers one line at a time, until there are no more.
func (s *Server) Serve(in io.Reader, out io.Writer) error {
	e := json.NewEncoder(out)
	e.SetEscapeHTML(false)
	var failed error
	wire.EachLine(in, func(line []byte) {
		m := tape.Entry{Msg: line}.Parse()
		if !m.IsRequest() || failed != nil {
			return
		}
		r := s.answer(m)
		r.Version, r.ID = "2.0", m.ID
		failed = e.Encode(r)
	})
	return failed
}

func (s *Server) answer(m tape.Message) response {
	switch m.Method {
	case "initialize", "server/discover":
		return s.introduce(m)
	case "ping", "logging/setLevel", "resources/subscribe", "resources/unsubscribe":
		return response{Result: json.RawMessage("{}")}
	}
	// The same question can have another answer the second time. After the last one, it stays.
	var last *said
	asked := what(m.Params)
	for _, h := range s.heard[m.Method] {
		if !reflect.DeepEqual(h.asked, asked) {
			continue
		}
		last = h
		if !h.used {
			break
		}
	}
	if last == nil {
		return response{Error: &tape.Error{Code: neverHeard, Message: "yamabiko never heard this question: " + m.Method}}
	}
	last.used = true
	return response{Result: last.result, Error: last.err}
}

// introduce says who the server is. A tape has one of the two ways, and the client can use the other.
func (s *Server) introduce(m tape.Message) response {
	var was struct {
		Protocol     string          `json:"protocolVersion"`
		Info         json.RawMessage `json:"serverInfo"`
		Capabilities json.RawMessage `json:"capabilities"`
		Instructions string          `json:"instructions,omitempty"`
		Meta         struct {
			Info json.RawMessage `json:"io.modelcontextprotocol/serverInfo"`
		} `json:"_meta"`
	}
	for _, method := range []string{"initialize", "server/discover"} {
		for _, h := range s.heard[method] {
			if h.result != nil {
				_ = json.Unmarshal(h.result, &was)
			}
		}
	}
	if was.Info == nil {
		was.Info = was.Meta.Info
	}
	if was.Info == nil {
		was.Info, _ = json.Marshal(map[string]string{"name": s.name, "version": "0"})
	}
	if was.Capabilities == nil { // a tape that somebody wrote by hand
		can := map[string]any{}
		for method := range s.heard {
			kind, _, _ := strings.Cut(method, "/")
			if kind == "tools" || kind == "resources" || kind == "prompts" {
				can[kind] = struct{}{}
			}
		}
		was.Capabilities, _ = json.Marshal(can)
	}
	about := map[string]any{"capabilities": was.Capabilities, "instructions": was.Instructions}
	if m.Method == "server/discover" {
		about["supportedVersions"] = []string{stateless}
		about["resultType"] = "complete"
		about["ttlMs"], about["cacheScope"] = 0, "private"
		about["_meta"] = map[string]any{"io.modelcontextprotocol/serverInfo": was.Info}
	} else {
		var asked struct {
			Protocol string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(m.Params, &asked)
		about["serverInfo"], about["protocolVersion"] = was.Info, newest
		if asked.Protocol != "" && asked.Protocol < newest {
			about["protocolVersion"] = asked.Protocol
		}
	}
	result, _ := json.Marshal(about)
	return response{Result: result}
}
