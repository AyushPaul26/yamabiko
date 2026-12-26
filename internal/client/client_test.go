package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Joaopedroaquino/yamabiko/internal/tape"
	"github.com/Joaopedroaquino/yamabiko/internal/teahouse"
)

func connect(t *testing.T, target Target, o Options) *Session {
	t.Helper()
	s, err := Connect(t.Context(), target, o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func request(t *testing.T, s *Session, method, params string) Answer {
	t.Helper()
	a, err := s.Request(t.Context(), method, json.RawMessage(params))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestFindsAndCallsInEveryVersionOfTheProtocol(t *testing.T) {
	for _, version := range []string{"2025-06-18", "2025-11-25", "2026-07-28"} {
		t.Run(version, func(t *testing.T) {
			s := connect(t, Target{Name: "teahouse", Command: teahouse.Path(t)}, Options{Protocol: version})
			if s.Info.Protocol != version || s.Info.Name != "teahouse" {
				t.Fatalf("it says that it is %+v", s.Info)
			}
			for kind, want := range map[string]int{"tools": 5, "resources": 3, "templates": 1, "prompts": 1} {
				got, err := s.List(t.Context(), kind)
				if err != nil || len(got) != want {
					t.Errorf("%d %s, and not %d: %v", len(got), kind, want, err)
				}
			}
			a := request(t, s, "tools/call", `{"name":"search_menu","arguments":{"kind":"green"}}`)
			if !bytes.Contains(a.Result, []byte("Gyokuro")) || a.Ms <= 0 {
				t.Errorf("the answer is %s, in %v ms", a.Result, a.Ms)
			}
			a = request(t, s, "resources/read", `{"uri":"teahouse://tea/sencha"}`)
			if !bytes.Contains(a.Result, []byte("60 seconds at 75 degrees")) {
				t.Errorf("the resource is %s", a.Result)
			}
			a = request(t, s, "prompts/get", `{"name":"recommend","arguments":{"mood":"tired"}}`)
			if !bytes.Contains(a.Result, []byte("feels tired")) {
				t.Errorf("the prompt is %s", a.Result)
			}
		})
	}
}

func TestAnErrorOfTheServerIsAnAnswer(t *testing.T) {
	s := connect(t, Target{Command: teahouse.Path(t)}, Options{})
	a := request(t, s, "tools/call", `{"name":"smash_cups"}`)
	if !bytes.Contains(a.Result, []byte(`"isError":true`)) {
		t.Errorf("a tool that fails gave %s", a.Result)
	}
	a = request(t, s, "tools/call", `{"name":"nothing"}`)
	if a.Error == nil || a.Result != nil {
		t.Errorf("a tool that does not exist gave %+v", a)
	}
}

func TestAskingAgainGoesToTheServerAgain(t *testing.T) {
	s := connect(t, Target{Command: teahouse.Path(t)}, Options{})
	for range 3 {
		if _, err := s.List(t.Context(), "tools"); err != nil {
			t.Fatal(err)
		}
	}
	asked := 0
	for _, x := range tape.Exchanges(s.Tape.Entries()) {
		if x.Asked.Method == "tools/list" {
			asked++
		}
	}
	if asked != 3 {
		t.Errorf("the server heard %d of 3 questions", asked)
	}
}

func TestALineThatIsNotAMessageIsShownAndDoesNotEndIt(t *testing.T) {
	s := connect(t, Target{Command: teahouse.Path(t), Args: []string{"--noisy"}}, Options{})
	request(t, s, "tools/list", "")
	for _, e := range s.Tape.Entries() {
		if e.From == tape.Server && e.Text == "Teahouse is running!" {
			return
		}
	}
	t.Error("the line is not in the tape")
}

func TestAServerAsksInTheMiddleOfACall(t *testing.T) {
	for _, version := range []string{"2025-11-25", "2026-07-28"} {
		t.Run(version, func(t *testing.T) {
			s := connect(t, Target{Command: teahouse.Path(t)}, Options{Protocol: version, Ask: func(_ context.Context, q Question) (Reply, error) {
				if q.Message != "Who is the table for?" || !bytes.Contains(q.Schema, []byte("quiet")) {
					t.Errorf("it asked %+v", q)
				}
				return Reply{Action: "accept", Content: map[string]any{"name": "Hearn"}}, nil
			}})
			a := request(t, s, "tools/call", `{"name":"reserve_table","arguments":{"people":2}}`)
			if !bytes.Contains(a.Result, []byte("A table for 2, for Hearn.")) {
				t.Errorf("it answered %s", a.Result)
			}
		})
	}
}

func TestACallCanBeStopped(t *testing.T) {
	s := connect(t, Target{Command: teahouse.Path(t)}, Options{})
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := s.Request(ctx, "tools/call", json.RawMessage(`{"name":"brew","arguments":{"tea":"Sencha","seconds":10}}`)); err == nil {
		t.Error("it finished")
	}
	if time.Since(start) > 2*time.Second {
		t.Error("it took too long to stop")
	}
}

func TestAServerThatFailsSaysWhy(t *testing.T) {
	for name, c := range map[string]struct {
		target Target
		want   string
	}{
		"no program":     {Target{Command: "this-does-not-exist"}, "there is no program called this-does-not-exist"},
		"a wrong flag":   {Target{Command: teahouse.Path(t), Args: []string{"--wrong"}}, "the server did not answer"},
		"nothing at all": {Target{}, "no command and no address"},
		"not a web page": {Target{URL: "ftp://teahouse"}, "has to start with http://"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Connect(t.Context(), c.target, Options{})
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("it says %v", err)
			}
		})
	}
}

// strange is a server over HTTP that has a field that no library knows.
func strange(t *testing.T, stateless bool) *httptest.Server {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "strange", Version: "1"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "hello"}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "hi"}}}, nil, nil
	})
	inner := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: stateless, JSONResponse: true})
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer the-secret" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		record := httptest.NewRecorder()
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		inner.ServeHTTP(record, r)
		for k, v := range record.Header() {
			if k != "Content-Length" {
				w.Header()[k] = v
			}
		}
		w.WriteHeader(record.Code)
		body := strings.Replace(record.Body.String(), `"name":"hello"`, `"name":"hello","colour":"red"`, 1)
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(web.Close)
	return web
}

func TestOverHTTPItShowsWhatTheLibraryDoesNotKnow(t *testing.T) {
	for _, stateless := range []bool{true, false} {
		t.Run(fmt.Sprintf("stateless %v", stateless), func(t *testing.T) {
			s := connect(t, Target{
				URL: strange(t, stateless).URL + "/mcp?key=in-the-address", Headers: map[string]string{"Authorization": "Bearer the-secret"},
			}, Options{})
			tools, err := s.List(t.Context(), "tools")
			if err != nil || len(tools) != 1 || !bytes.Contains(tools[0], []byte(`"colour":"red"`)) {
				t.Errorf("the tools are %s: %v", tools, err)
			}
			if a := request(t, s, "tools/call", `{"name":"hello"}`); !bytes.Contains(a.Result, []byte("hi")) {
				t.Errorf("it answered %s", a.Result)
			}
			var file bytes.Buffer
			if err := tape.Write(&file, s.Tape.Header(), s.Tape.Entries()); err != nil {
				t.Fatal(err)
			}
			for _, secret := range []string{"the-secret", "in-the-address"} {
				if strings.Contains(file.String(), secret) {
					t.Errorf("%q is in the tape", secret)
				}
			}
		})
	}
}

func TestOverHTTPARefusalIsClear(t *testing.T) {
	_, err := Connect(t.Context(), Target{URL: strange(t, true).URL}, Options{})
	if err == nil || !strings.Contains(err.Error(), "403 Forbidden") {
		t.Errorf("it says %v", err)
	}
}

func TestAHeaderIsOnlyForTheServerThatItIsFor(t *testing.T) {
	var heard []string
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		heard = append(heard, r.Header.Get("X-Key")+r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusTeapot)
	}))
	defer other.Close()
	server := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusTemporaryRedirect))
	defer server.Close()
	_, err := Connect(t.Context(), Target{URL: server.URL + "/mcp", Headers: map[string]string{"X-Key": "secret", "Authorization": "Bearer secret"}}, Options{})
	if err == nil || strings.Contains(strings.Join(heard, ""), "secret") {
		t.Errorf("the other server heard %q, and the error is %v", heard, err)
	}
}
