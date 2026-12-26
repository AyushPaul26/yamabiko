package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/Joaopedroaquino/yamabiko/internal/client"
	"github.com/Joaopedroaquino/yamabiko/internal/home"
	"github.com/Joaopedroaquino/yamabiko/internal/project"
	"github.com/Joaopedroaquino/yamabiko/internal/tape"
)

// Engine has the conversations that are open.
type Engine struct {
	version string
	home    string
	emit    func(event string, data any)

	files     sync.Mutex // one at a time writes in a project
	mu        sync.Mutex
	variables map[string]Variables // by the path of the project
	sessions  map[string]*client.Session
	asks      map[int]chan client.Reply
	lastAsk   int
	following map[string]context.CancelFunc // tapes that the app is looking at
	listening map[string]*listening         // by the path of the project and the name of the server
}

// Variables are the values for ${NAME} in a project. The app keeps them, encrypted.
type Variables map[string]string

// New starts an engine with nothing open.
func New(version string) (*Engine, error) {
	dir, err := home.Dir()
	return &Engine{
		version: version, home: dir, emit: func(string, any) {},
		variables: map[string]Variables{}, sessions: map[string]*client.Session{},
		asks: map[int]chan client.Reply{}, following: map[string]context.CancelFunc{},
		listening: map[string]*listening{},
	}, err
}

// Project is a file with servers.
type Project struct {
	Path     string          `json:"path"`
	Name     string          `json:"name"`
	Borrowed bool            `json:"borrowed"` // it belongs to another program, so it is only read
	Servers  []project.Named `json:"servers"`
}

// Hello is what the app needs to draw its first window.
type Hello struct {
	Home     string          `json:"home"`
	Projects []Known         `json:"projects"`
	Places   []project.Place `json:"places"`
}

// Known is a project that was open before.
type Known struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

// Hello implements the first question of the app.
func (e *Engine) Hello() (Hello, error) {
	h := Hello{Home: e.home, Projects: []Known{}, Places: project.Places()}
	for _, path := range e.recent() {
		if _, err := os.Stat(path); err == nil {
			h.Projects = append(h.Projects, Known{path, nameOf(path)})
		}
	}
	return h, nil
}

// nameOf says where a file is from. Most of them are called mcp.json, so the folder says more.
func nameOf(path string) string {
	for _, p := range project.Places() {
		if p.Path == path {
			return p.Name
		}
	}
	name := strings.TrimSuffix(filepath.Base(path), ".json")
	if trimmed := strings.Trim(name, "."); trimmed != "mcp" {
		return trimmed
	}
	dir := filepath.Dir(path)
	if base := filepath.Base(dir); strings.HasPrefix(base, ".") { // .cursor/mcp.json
		dir = filepath.Dir(dir)
	}
	return filepath.Base(dir)
}

func (e *Engine) list() string { return filepath.Join(e.home, "projects.json") }

func (e *Engine) recent() []string {
	var paths []string
	b, err := os.ReadFile(e.list())
	if err == nil {
		_ = json.Unmarshal(b, &paths)
	}
	return paths
}

func (e *Engine) remember(path string, keep bool) error {
	e.files.Lock()
	defer e.files.Unlock()
	was := e.recent()
	if keep && slices.Contains(was, path) {
		return nil
	}
	paths := slices.DeleteFunc(slices.Clone(was), func(p string) bool { return p == path })
	if keep {
		paths = append(paths, path)
	}
	b, err := json.MarshalIndent(paths, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(e.home, 0o700); err != nil {
		return err
	}
	return project.Save(e.list(), b)
}

// OpenProject reads a file, and remembers it.
func (e *Engine) OpenProject(path string) (Project, error) {
	f, err := project.Read(path)
	if err != nil {
		return Project{}, err
	}
	p, err := describe(path, f)
	if err != nil {
		return Project{}, err
	}
	return p, e.remember(path, true)
}

func describe(path string, f *project.File) (Project, error) {
	servers, err := f.Servers()
	return Project{Path: path, Name: nameOf(path), Borrowed: project.Borrowed(path), Servers: servers}, err
}

// NewProject makes an empty file.
func (e *Engine) NewProject(path string) (Project, error) {
	if err := project.Create(path); err != nil && !errors.Is(err, os.ErrExist) {
		return Project{}, err
	}
	return e.OpenProject(path)
}

// Forget takes a project out of the list. The file stays.
func (e *Engine) Forget(path string) error { return e.remember(path, false) }

func (e *Engine) change(path string, how func(*project.File) error) (Project, error) {
	if project.Borrowed(path) {
		return Project{}, errors.New("another program writes in this file all the time. Change the server there")
	}
	e.files.Lock()
	defer e.files.Unlock()
	f, err := project.Read(path) // again, because somebody could have changed it
	if err != nil {
		return Project{}, err
	}
	if err := how(f); err != nil {
		return Project{}, err
	}
	if err := f.Write(); err != nil {
		return Project{}, err
	}
	return describe(path, f)
}

// SaveServer adds a server, or changes the one that was called was.
func (e *Engine) SaveServer(path, was string, n project.Named) (Project, error) {
	return e.change(path, func(f *project.File) error { return f.Put(was, n) })
}

// RemoveServer takes a server out of the file.
func (e *Engine) RemoveServer(path, name string) (Project, error) {
	return e.change(path, func(f *project.File) error { f.Remove(name); return nil })
}

// SetVariables gives the values of every project.
func (e *Engine) SetVariables(all map[string]Variables) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.variables = all
}

// Connecting is a server to connect to. The app chooses the name of the session, because the first
// messages arrive before the answer.
type Connecting struct {
	Session  string `json:"session"`
	Path     string `json:"path"`
	Name     string `json:"name"`
	Protocol string `json:"protocol"`
}

// Connected is an open conversation, or the variables without a value.
type Connected struct {
	Info    *client.Info `json:"info,omitempty"`
	Missing []string     `json:"missing,omitempty"`
}

type entryEvent struct {
	Session string     `json:"session"`
	Entry   tape.Entry `json:"entry"`
}

type changedEvent struct {
	Session string `json:"session"`
	Kind    string `json:"kind"`
}

type goneEvent struct {
	Session string `json:"session"`
}

type askEvent struct {
	Ask      int             `json:"ask"`
	Session  string          `json:"session"`
	Question client.Question `json:"question"`
}

type answeredEvent struct {
	Ask int `json:"ask"`
}

type browseEvent struct {
	URL string `json:"url"`
}

// server reads how to reach a server: as it is written, and with the values of its variables.
func (e *Engine) server(path, name string) (written, filled project.Server, missing []string, err error) {
	f, err := project.Read(path)
	if err != nil {
		return written, filled, nil, err
	}
	if written, err = f.Server(name); err != nil {
		return written, filled, nil, err
	}
	if written.Type == "sse" {
		return written, filled, nil, errors.New("this server speaks SSE, the old way of MCP over HTTP. Yamabiko only knows the one that came after. Many servers have both, at another address")
	}
	e.mu.Lock()
	values := e.variables[path]
	e.mu.Unlock()
	filled, missing = written.Fill(func(name string) (string, bool) {
		if v, ok := values[name]; ok {
			return v, true
		}
		return os.LookupEnv(name)
	})
	return written, filled, missing, nil
}

// Connect starts a server of a project, and says hello to it.
func (e *Engine) Connect(ctx context.Context, c Connecting) (Connected, error) {
	e.mu.Lock()
	_, taken := e.sessions[c.Session]
	e.mu.Unlock()
	if taken || c.Session == "" {
		return Connected{}, errors.New("this session is already open")
	}
	_, server, missing, err := e.server(c.Path, c.Name)
	if err != nil || len(missing) > 0 {
		return Connected{Missing: missing}, err
	}
	dir := server.Cwd
	if !filepath.IsAbs(dir) { // from the file, so that it works for the whole team
		dir = filepath.Join(filepath.Dir(c.Path), dir)
	}
	waiting, cancel := context.WithTimeout(ctx, client.Patience)
	defer cancel()
	s, err := client.Connect(waiting, client.Target{
		Name: c.Name, Command: server.Command, Args: server.Args, Env: server.Env, Alone: true, Dir: dir, URL: server.URL, Headers: server.Headers,
	}, client.Options{
		Version: e.version, Protocol: c.Protocol,
		On:      func(t tape.Entry) { e.emit("entry", entryEvent{c.Session, t}) },
		Changed: func(kind string) { e.emit("changed", changedEvent{c.Session, kind}) },
		Browse:  func(url string) { e.emit("browse", browseEvent{url}) },
		Ask:     func(ctx context.Context, q client.Question) (client.Reply, error) { return e.ask(ctx, c.Session, q) },
	})
	if err != nil {
		if errors.Is(waiting.Err(), context.DeadlineExceeded) {
			err = fmt.Errorf("%s said nothing for %v", c.Name, client.Patience)
		}
		return Connected{}, err
	}
	e.mu.Lock()
	e.sessions[c.Session] = s
	e.mu.Unlock()
	go func() {
		<-s.Gone()
		e.mu.Lock()
		delete(e.sessions, c.Session)
		e.mu.Unlock()
		e.emit("gone", goneEvent{c.Session})
	}()
	return Connected{Info: &s.Info}, nil
}

func (e *Engine) ask(ctx context.Context, session string, q client.Question) (client.Reply, error) {
	came := make(chan client.Reply, 1)
	e.mu.Lock()
	e.lastAsk++
	id := e.lastAsk
	e.asks[id] = came
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		delete(e.asks, id)
		e.mu.Unlock()
		e.emit("answered", answeredEvent{id})
	}()
	e.emit("ask", askEvent{id, session, q})
	select {
	case r := <-came:
		return r, nil
	case <-ctx.Done():
		return client.Reply{}, ctx.Err()
	}
}

// Reply is what the person said to a question of a server.
func (e *Engine) Reply(id int, r client.Reply) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	came := e.asks[id]
	if came == nil {
		return errors.New("the server does not wait for this any more")
	}
	delete(e.asks, id)
	came <- r
	return nil
}

func (e *Engine) session(id string) (*client.Session, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if s := e.sessions[id]; s != nil {
		return s, nil
	}
	return nil, errors.New("this server is not connected")
}

// Disconnect ends a conversation.
func (e *Engine) Disconnect(id string) {
	if s, err := e.session(id); err == nil {
		s.Close()
	}
}

// List gets the tools, resources, templates or prompts of a server.
func (e *Engine) List(ctx context.Context, id, kind string) ([]json.RawMessage, error) {
	s, err := e.session(id)
	if err != nil {
		return nil, err
	}
	return s.List(ctx, kind)
}

// Request sends one request.
func (e *Engine) Request(ctx context.Context, id, method string, params json.RawMessage) (client.Answer, error) {
	s, err := e.session(id)
	if err != nil {
		return client.Answer{}, err
	}
	return s.Request(ctx, method, params)
}

// stop ends everything, at the same time, because each server can take some seconds.
func (e *Engine) stop() {
	e.mu.Lock()
	var closing sync.WaitGroup
	for _, s := range e.sessions {
		closing.Go(s.Close)
	}
	for _, stop := range e.following {
		stop()
	}
	for _, l := range e.listening {
		l.stop()
	}
	e.mu.Unlock()
	closing.Wait()
}
