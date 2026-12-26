package engine

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Joaopedroaquino/yamabiko/internal/teahouse"
)

// app is the other side of the engine.
type app struct {
	t     *testing.T
	in    io.Writer
	next  int
	lines chan response
	seen  []response
}

func start(t *testing.T) *app {
	t.Helper()
	t.Setenv("YAMABIKO_HOME", t.TempDir())
	e, err := New("test")
	if err != nil {
		t.Fatal(err)
	}
	inRead, in := io.Pipe()
	out, outWrite := io.Pipe()
	a := &app{t: t, in: in, lines: make(chan response, 1000)}
	done := make(chan error, 1)
	go func() { done <- e.Serve(t.Context(), inRead, outWrite) }()
	go func() {
		lines := bufio.NewScanner(out)
		lines.Buffer(nil, 1<<24)
		for lines.Scan() {
			var r response
			_ = json.Unmarshal(lines.Bytes(), &r)
			a.lines <- r
		}
	}()
	t.Cleanup(func() {
		_ = in.Close()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(10 * time.Second):
			t.Error("the engine did not stop")
		}
	})
	return a
}

func (a *app) send(method string, params any) int {
	a.next++
	b, _ := json.Marshal(params)
	_, _ = fmt.Fprintf(a.in, `{"id":%d,"method":%q,"params":%s}`+"\n", a.next, method, b)
	return a.next
}

// wait gives the first line that is what somebody waits for, also one that came before.
func (a *app) wait(is func(response) bool) response {
	a.t.Helper()
	for i, r := range a.seen {
		if is(r) {
			a.seen = append(a.seen[:i], a.seen[i+1:]...)
			return r
		}
	}
	late := time.After(15 * time.Second)
	for {
		select {
		case r := <-a.lines:
			if is(r) {
				return r
			}
			a.seen = append(a.seen, r)
		case <-late:
			a.t.Fatal("it did not come")
		}
	}
}

func (a *app) event(name string) string {
	a.t.Helper()
	b, _ := json.Marshal(a.wait(func(r response) bool { return r.Event == name }).Data)
	return string(b)
}

// ask gives the result as text, or the error.
func (a *app) ask(method string, params any) (string, string) {
	a.t.Helper()
	id := a.send(method, params)
	r := a.wait(func(r response) bool { return r.ID == id })
	b, _ := json.Marshal(r.Result)
	return string(b), r.Error
}

type o = map[string]any

func TestAProjectFromNothingToAnAnswer(t *testing.T) {
	a := start(t)
	path := filepath.Join(t.TempDir(), "shop", ".mcp.json")
	_ = os.Mkdir(filepath.Dir(path), 0o700)
	if got, err := a.ask("newProject", o{"path": path}); err != "" || !strings.Contains(got, `"name":"shop"`) {
		t.Fatal(got, err)
	}
	if got, err := a.ask("saveServer", o{"path": path, "server": o{"name": "tea", "command": teahouse.Path(t), "env": o{"KEY": "${TEA_KEY}"}}}); err != "" || !strings.Contains(got, "TEA_KEY") {
		t.Fatal(got, err)
	}
	if got, _ := a.ask("connect", o{"session": "s1", "path": path, "name": "tea"}); got != `{"missing":["TEA_KEY"]}` {
		t.Errorf("without the variable it says %s", got)
	}
	a.ask("variables", o{path: o{"TEA_KEY": "1"}})
	if got, err := a.ask("connect", o{"session": "s1", "path": path, "name": "tea"}); err != "" || !strings.Contains(got, `"protocol":"2026-07-28"`) {
		t.Fatal(got, err)
	}
	if got := a.event("entry"); !strings.Contains(got, `"session":"s1"`) {
		t.Errorf("the first entry is %s", got)
	}
	if got, _ := a.ask("list", o{"session": "s1", "kind": "tools"}); !strings.Contains(got, "brew") {
		t.Errorf("the tools are %s", got)
	}
	if got, _ := a.ask("hello", o{}); !strings.Contains(got, `"name":"shop"`) {
		t.Errorf("it forgot the project: %s", got)
	}

	// What was said becomes a tape, and the tape a test.
	if got, _ := a.ask("request", o{"session": "s1", "method": "tools/call", "params": o{"name": "search_menu"}}); !strings.Contains(got, "Sencha") {
		t.Errorf("the answer is %s", got)
	}
	a.ask("saveTape", o{"session": "s1"})
	got, _ := a.ask("tapes", o{})
	var tapes []Kept
	if _ = json.Unmarshal([]byte(got), &tapes); len(tapes) != 1 || tapes[0].Name != "tea" {
		t.Fatalf("the tapes are %s", got)
	}
	if got, err := a.ask("check", o{"session": "s1", "path": tapes[0].Path}); err != "" || strings.Contains(got, "different") || !strings.Contains(got, "search_menu") {
		t.Errorf("the check says %s %s", got, err)
	}

	a.ask("disconnect", o{"session": "s1"})
	a.event("gone")
	if _, err := a.ask("list", o{"session": "s1", "kind": "tools"}); err != "this server is not connected" {
		t.Errorf("after the end it says %q", err)
	}
	if _, err := a.ask("deleteTape", o{"path": path}); err == "" {
		t.Error("it deleted a file that is not a tape")
	}
	if _, err := a.ask("deleteTape", o{"path": tapes[0].Path}); err != "" {
		t.Error(err)
	}
}

func connected(t *testing.T) *app {
	t.Helper()
	a := start(t)
	path := filepath.Join(t.TempDir(), "mcp.json")
	b, _ := json.Marshal(o{"mcpServers": o{"tea": o{"command": teahouse.Path(t)}}})
	_ = os.WriteFile(path, b, 0o600)
	if _, err := a.ask("connect", o{"session": "s", "path": path, "name": "tea"}); err != "" {
		t.Fatal(err)
	}
	return a
}

func TestAPersonAnswersAServer(t *testing.T) {
	a := connected(t)
	id := a.send("request", o{"session": "s", "method": "tools/call", "params": o{"name": "reserve_table", "arguments": o{"people": 3}}})
	var asked askEvent
	_ = json.Unmarshal([]byte(a.event("ask")), &asked)
	if _, err := a.ask("reply", o{"ask": asked.Ask, "reply": o{"action": "accept", "content": o{"name": "Koizumi"}}}); err != "" {
		t.Error(err)
	}
	a.event("answered")
	b, _ := json.Marshal(a.wait(func(r response) bool { return r.ID == id }).Result)
	if !strings.Contains(string(b), "for Koizumi") {
		t.Errorf("the answer is %s", b)
	}
	if _, err := a.ask("reply", o{"ask": asked.Ask, "reply": o{"action": "accept"}}); err == "" {
		t.Error("it can answer twice")
	}
}

func TestACallIsStopped(t *testing.T) {
	a := connected(t)
	id := a.send("request", o{"session": "s", "method": "tools/call", "params": o{"name": "brew", "arguments": o{"tea": "Sencha", "seconds": 12}}})
	for !strings.Contains(a.event("entry"), "notifications/progress") {
		continue
	}
	a.ask("cancel", o{"request": id})
	if r := a.wait(func(r response) bool { return r.ID == id }); r.Error != "stopped" {
		t.Errorf("it says %+v", r)
	}
}

func TestATapeIsFollowedWhileSomebodyWritesIt(t *testing.T) {
	a := start(t)
	path := filepath.Join(t.TempDir(), "a.jsonl")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	_, _ = f.WriteString(`{"yamabiko":1,"name":"a"}` + "\n" + `{"n":1,"from":"server","text":"one"}` + "\n")
	if got, _ := a.ask("openTape", o{"path": path}); !strings.Contains(got, `"text":"one"`) {
		t.Errorf("it opened %s", got)
	}
	_, _ = f.WriteString(`{"n":2,"from":"server","text":"two"}` + "\n")
	if got := a.event("tape"); !strings.Contains(got, `"text":"two"`) {
		t.Errorf("then came %s", got)
	}
}

func TestAnotherClientIsHeard(t *testing.T) {
	a := start(t)
	path := filepath.Join(t.TempDir(), "mcp.json")
	web := teahouse.Web(t)
	b, _ := json.Marshal(o{"mcpServers": o{
		"far":  o{"url": web, "headers": o{"X-Key": "${TEA_KEY}"}},
		"near": o{"command": "./tea", "args": []string{"--noisy"}, "env": o{"KEY": "${TEA_KEY}"}},
	}})
	_ = os.WriteFile(path, b, 0o600)

	// A command: the client runs Yamabiko, and the secret keeps its name.
	got, err := a.ask("listen", o{"path": path, "name": "near"})
	var near Listened
	_ = json.Unmarshal([]byte(got), &near)
	if want := []string{"listen", "--name", "near", "--", filepath.Join(filepath.Dir(path), "tea"), "--noisy"}; err != "" || !slices.Equal(near.Server.Args, want) || near.Server.Env["KEY"] != "${TEA_KEY}" {
		t.Errorf("it says %s %s", got, err)
	}

	// An address: it opens another one, and writes the tape.
	if got, _ := a.ask("listen", o{"path": path, "name": "far"}); !strings.Contains(got, `"missing":["TEA_KEY"]`) {
		t.Errorf("without the variable it says %s", got)
	}
	a.ask("variables", o{path: o{"TEA_KEY": "1"}})
	got, err = a.ask("listen", o{"path": path, "name": "far"})
	var far Listened
	_ = json.Unmarshal([]byte(got), &far)
	if err != "" || far.Server.URL == "" || far.Server.URL == web || strings.Contains(got, "X-Key") {
		t.Fatal(got, err)
	}
	if again, _ := a.ask("listen", o{"path": path, "name": "far"}); again != got {
		t.Errorf("the second time it says %s, and not %s", again, got)
	}
	a.ask("openTape", o{"path": far.Tape})
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, far.Server.URL, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	_ = res.Body.Close()
	if got := a.event("tape"); !strings.Contains(got, "tools/list") {
		t.Errorf("the app saw %s", got)
	}
	a.ask("stopListening", o{"path": path, "name": "far"})
	if res, err := http.DefaultClient.Do(req.Clone(t.Context())); err == nil {
		_ = res.Body.Close()
		t.Error("it still listens")
	}
}
