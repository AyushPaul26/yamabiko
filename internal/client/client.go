// Package client is a conversation with one server.
//
// The MCP library speaks the protocol: versions, headers, logins and questions in the middle of a call.
// But no answer comes from it. An answer comes from the tape, with every field that the server sent.
package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Joaopedroaquino/yamabiko/internal/tape"
	"github.com/Joaopedroaquino/yamabiko/internal/wire"
)

// Target is a server, either a program of this computer or an address.
type Target struct {
	Name    string
	Command string
	Args    []string
	Env     map[string]string
	Alone   bool // of the environment of Yamabiko, only what every program needs goes to the server
	Dir     string
	URL     string
	Headers map[string]string
}

// Question is something that a server asks in the middle of a call.
type Question struct {
	Message string          `json:"message"`
	Schema  json.RawMessage `json:"schema,omitempty"`
	URL     string          `json:"url,omitempty"`
}

// Reply is what a person says to a question. The action is accept, decline or cancel.
type Reply struct {
	Action  string         `json:"action"`
	Content map[string]any `json:"content,omitempty"`
}

// Options are the parts of a conversation that somebody else has to do.
type Options struct {
	Version  string // of Yamabiko
	Protocol string // the newest version of MCP to offer. Empty is the newest of all
	On       func(tape.Entry)
	Ask      func(context.Context, Question) (Reply, error)
	Changed  func(kind string)
	Browse   func(address string) // opens a page where a person logs in
}

// Info is what a server says about itself.
type Info struct {
	Name         string          `json:"name"`
	Title        string          `json:"title,omitempty"`
	Version      string          `json:"version"`
	Protocol     string          `json:"protocol"`
	Instructions string          `json:"instructions,omitempty"`
	Capabilities json.RawMessage `json:"capabilities"`
}

// Answer is what came back from a request. When the server refused, Error has its reason.
type Answer struct {
	N      int             `json:"n"` // where it is in the tape
	Result json.RawMessage `json:"result,omitempty"`
	Error  *tape.Error     `json:"error,omitempty"`
	Ms     float64         `json:"ms"`
	// Doubt is what the MCP library did not accept in the answer. Another client may not either.
	Doubt string `json:"doubt,omitempty"`
}

// Session is an open conversation.
type Session struct {
	Tape *tape.Recorder
	Info Info

	session *mcp.ClientSession
	tokens  atomic.Int64
	alone   sync.Mutex
	gone    chan struct{}
}

// Connect starts a conversation.
func Connect(ctx context.Context, t Target, o Options) (*Session, error) {
	record := tape.NewRecorder(t.Name, o.On)
	options := &mcp.ClientOptions{Capabilities: &mcp.ClientCapabilities{}}
	if o.Ask != nil {
		options.Capabilities.Elicitation = &mcp.ElicitationCapabilities{
			Form: &mcp.FormElicitationCapabilities{}, URL: &mcp.URLElicitationCapabilities{},
		}
		options.ElicitationHandler = asker(o.Ask)
	}
	if o.Changed != nil {
		options.ToolListChangedHandler = func(context.Context, *mcp.ToolListChangedRequest) { o.Changed("tools") }
		options.PromptListChangedHandler = func(context.Context, *mcp.PromptListChangedRequest) { o.Changed("prompts") }
		options.ResourceListChangedHandler = func(context.Context, *mcp.ResourceListChangedRequest) { o.Changed("resources") }
	}
	transport, err := t.transport(record, o)
	if err != nil {
		return nil, err
	}
	me := &mcp.Implementation{Name: "yamabiko", Title: "Yamabiko", Version: o.Version}
	session, err := mcp.NewClient(me, options).Connect(ctx, transport, &mcp.ClientSessionOptions{ProtocolVersion: o.Protocol})
	if err != nil {
		return nil, explain(err, record)
	}
	s := &Session{Tape: record, session: session, gone: make(chan struct{}), Info: about(session.InitializeResult())}
	go func() {
		_ = session.Wait()
		close(s.gone)
	}()
	return s, nil
}

func (t Target) transport(record *tape.Recorder, o Options) (mcp.Transport, error) {
	if t.URL == "" {
		if t.Command == "" {
			return nil, errors.New("this server has no command and no address")
		}
		return &wire.Stdio{Command: t.Command, Args: t.Args, Env: environment(t.Env, t.Alone), Dir: t.Dir, Tape: record}, nil
	}
	u, err := url.Parse(t.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errors.New("the address has to start with http:// or https://")
	}
	h := &mcp.StreamableClientTransport{
		Endpoint:   t.URL,
		HTTPClient: &http.Client{Transport: &wire.HTTP{Tape: record, Headers: t.Headers, Home: u.Scheme + "://" + u.Host}},
	}
	if o.Browse != nil && !hasLogin(t.Headers) {
		if h.OAuthHandler, err = login(record, o.Browse); err != nil {
			return nil, err
		}
	}
	return h, nil
}

func hasLogin(headers map[string]string) bool {
	for name := range headers {
		if strings.EqualFold(name, "Authorization") {
			return true
		}
	}
	return false
}

// usual is what a program needs to run. The keys that a shell has, such as the ones of a cloud, are not here.
var usual = []string{
	"HOME", "LOGNAME", "PATH", "SHELL", "TERM", "USER", "LANG", "LC_ALL", "LC_CTYPE", "TZ", "TMPDIR", "SSL_CERT_FILE", "SSL_CERT_DIR", "NODE_EXTRA_CA_CERTS",
	"APPDATA", "COMSPEC", "HOMEDRIVE", "HOMEPATH", "LOCALAPPDATA", "PATHEXT", "PROCESSOR_ARCHITECTURE", "PROGRAMDATA", "PROGRAMFILES",
	"SYSTEMDRIVE", "SYSTEMROOT", "TEMP", "TMP", "USERNAME", "USERPROFILE", "WINDIR",
}

func environment(extra map[string]string, alone bool) []string {
	env := os.Environ()
	if alone {
		env = slices.DeleteFunc(env, func(line string) bool {
			name, _, _ := strings.Cut(line, "=")
			return !slices.Contains(usual, strings.ToUpper(name))
		})
	}
	for name, value := range extra {
		env = append(env, name+"="+value)
	}
	return env
}

func about(r *mcp.InitializeResult) Info {
	i := Info{Protocol: r.ProtocolVersion, Instructions: r.Instructions}
	if r.ServerInfo != nil {
		i.Name, i.Title, i.Version = r.ServerInfo.Name, r.ServerInfo.Title, r.ServerInfo.Version
	}
	i.Capabilities, _ = json.Marshal(r.Capabilities)
	return i
}

func asker(ask func(context.Context, Question) (Reply, error)) func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
	return func(ctx context.Context, r *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		q := Question{Message: r.Params.Message, URL: r.Params.URL}
		if r.Params.RequestedSchema != nil {
			q.Schema, _ = json.Marshal(r.Params.RequestedSchema)
		}
		reply, err := ask(ctx, q)
		if err != nil {
			return nil, err
		}
		return &mcp.ElicitResult{Action: reply.Action, Content: reply.Content}, nil
	}
}

// explain adds what the server said before it failed, because that is usually the reason.
func explain(err error, record *tape.Recorder) error {
	for _, e := range slices.Backward(record.Entries()) {
		switch {
		case e.HTTP != nil && e.HTTP.Status >= 400:
			return fmt.Errorf("the server answered %d %s", e.HTTP.Status, http.StatusText(e.HTTP.Status))
		case e.Text != "" && (e.From == tape.Stderr || e.From == tape.Server):
			return fmt.Errorf("the server did not answer. The last thing that it said: %s", e.Text)
		case e.From == tape.Note && strings.HasPrefix(e.Text, "stopped "):
			err = errors.New("the server " + e.Text[len("stopped "):])
		}
	}
	return err
}

// Gone is closed when the conversation ends, also when it was the server that left.
func (s *Session) Gone() <-chan struct{} { return s.gone }

// Close ends the conversation, and the program if there is one.
func (s *Session) Close() { _ = s.session.Close() }

// The names of what a server can list, with the method and the field that has it.
var lists = map[string]struct{ method, field string }{
	"tools":     {"tools/list", "tools"},
	"resources": {"resources/list", "resources"},
	"templates": {"resources/templates/list", "resourceTemplates"},
	"prompts":   {"prompts/list", "prompts"},
}

// List gets every page of tools, resources, templates or prompts.
func (s *Session) List(ctx context.Context, kind string) ([]json.RawMessage, error) {
	list, ok := lists[kind]
	if !ok {
		return nil, fmt.Errorf("there is no list of %s", kind)
	}
	all := []json.RawMessage{}
	cursor, seen := "", map[string]bool{}
	for {
		params, _ := json.Marshal(map[string]string{"cursor": cursor})
		a, err := s.Request(ctx, list.method, params)
		if err != nil {
			return nil, err
		}
		if a.Error != nil {
			return nil, a.Error
		}
		var page map[string]json.RawMessage
		var items []json.RawMessage
		if err := json.Unmarshal(a.Result, &page); err != nil {
			return nil, err
		}
		if raw, ok := page[list.field]; ok {
			if err := json.Unmarshal(raw, &items); err != nil {
				return nil, fmt.Errorf("%s in the answer is not a list", list.field)
			}
		}
		all = append(all, items...)
		cursor = ""
		if raw, ok := page["nextCursor"]; ok {
			_ = json.Unmarshal(raw, &cursor)
		}
		if cursor == "" {
			return all, nil
		}
		if seen[cursor] {
			return all, fmt.Errorf("the server gives the page %q again and again", cursor)
		}
		seen[cursor] = true
	}
}

// Request sends one request, and waits for its answer. The error is for when there was no answer.
func (s *Session) Request(ctx context.Context, method string, params json.RawMessage) (Answer, error) {
	if len(params) == 0 {
		params = json.RawMessage("{}")
	}
	send, ok := methods[method]
	if !ok {
		return Answer{}, fmt.Errorf("yamabiko does not send %s", method)
	}
	token := ""
	if method == "tools/call" || method == "prompts/get" {
		// The token is how the server says its progress, and how the answer is found in the tape.
		token = "yamabiko-" + strconv.FormatInt(s.tokens.Add(1), 10)
	} else {
		// These have no token, because no other client sends one. So they go one at a time.
		s.alone.Lock()
		defer s.alone.Unlock()
	}
	before := s.Tape.Len()
	err := send(ctx, s.session, params, token)
	if ctx.Err() != nil {
		return Answer{}, ctx.Err()
	}
	for _, x := range slices.Backward(tape.Exchanges(s.Tape.Since(before))) {
		if x.Asked.Method != method || tokenOf(x.Asked.Params) != token {
			continue
		}
		a := Answer{N: x.Answer.N, Result: x.Said.Result, Error: x.Said.Error, Ms: x.Answer.Ms}
		if err != nil && a.Error == nil {
			a.Doubt = err.Error()
		}
		return a, nil
	}
	if err == nil {
		err = errors.New("the server gave no answer")
	}
	return Answer{}, explain(err, s.Tape)
}

func tokenOf(params json.RawMessage) string {
	var p struct {
		Meta struct {
			Token any `json:"progressToken"`
		} `json:"_meta"`
	}
	_ = json.Unmarshal(params, &p)
	token, _ := p.Meta.Token.(string)
	return token
}

type sender func(ctx context.Context, s *mcp.ClientSession, params json.RawMessage, token string) error

// The library remembers a list for as long as the server says. A person who asks again wants to see what
// the server says now, so nothing that comes back can be remembered. The library keeps the same pointer
// that it gives, and the zero is how it knows that the time is over.
var methods = map[string]sender{
	"tools/list": func(ctx context.Context, s *mcp.ClientSession, params json.RawMessage, _ string) error {
		return send(params, func(p *mcp.ListToolsParams) error {
			r, err := s.ListTools(ctx, p)
			if err == nil {
				r.TTLMs = 0
			}
			return err
		})
	},
	"resources/list": func(ctx context.Context, s *mcp.ClientSession, params json.RawMessage, _ string) error {
		return send(params, func(p *mcp.ListResourcesParams) error {
			r, err := s.ListResources(ctx, p)
			if err == nil {
				r.TTLMs = 0
			}
			return err
		})
	},
	"resources/templates/list": func(ctx context.Context, s *mcp.ClientSession, params json.RawMessage, _ string) error {
		return send(params, func(p *mcp.ListResourceTemplatesParams) error {
			r, err := s.ListResourceTemplates(ctx, p)
			if err == nil {
				r.TTLMs = 0
			}
			return err
		})
	},
	"prompts/list": func(ctx context.Context, s *mcp.ClientSession, params json.RawMessage, _ string) error {
		return send(params, func(p *mcp.ListPromptsParams) error {
			r, err := s.ListPrompts(ctx, p)
			if err == nil {
				r.TTLMs = 0
			}
			return err
		})
	},
	"resources/read": func(ctx context.Context, s *mcp.ClientSession, params json.RawMessage, _ string) error {
		return send(params, func(p *mcp.ReadResourceParams) error {
			r, err := s.ReadResource(ctx, p)
			if err == nil {
				r.TTLMs = 0
			}
			return err
		})
	},
	"tools/call": func(ctx context.Context, s *mcp.ClientSession, params json.RawMessage, token string) error {
		var raw struct {
			Meta      map[string]any  `json:"_meta"`
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(params, &raw); err != nil {
			return fmt.Errorf("this cannot be sent: %w", err)
		}
		p := &mcp.CallToolParams{Meta: marked(raw.Meta, token), Name: raw.Name}
		if len(raw.Arguments) > 0 {
			p.Arguments = raw.Arguments // as it was written, so that a big number stays the same
		}
		_, err := s.CallTool(ctx, p)
		return err
	},
	"prompts/get": func(ctx context.Context, s *mcp.ClientSession, params json.RawMessage, token string) error {
		return send(params, func(p *mcp.GetPromptParams) error {
			p.Meta = marked(p.Meta, token)
			_, err := s.GetPrompt(ctx, p)
			return err
		})
	},
}

func marked(meta map[string]any, token string) map[string]any {
	meta = maps.Clone(meta)
	if meta == nil {
		meta = map[string]any{}
	}
	meta["progressToken"] = token
	return meta
}

func send[P any](params json.RawMessage, do func(*P) error) error {
	p := new(P)
	if err := json.Unmarshal(params, p); err != nil {
		return fmt.Errorf("this cannot be sent: %w", err)
	}
	return do(p)
}

// Patience is how long a server has to say who it is. The first run of npx downloads a lot.
const Patience = 90 * time.Second
