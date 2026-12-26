package listen

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Joaopedroaquino/yamabiko/internal/tape"
	"github.com/Joaopedroaquino/yamabiko/internal/wire"
)

func inFront(t *testing.T, address string) (*Web, *tape.Recorder) {
	t.Helper()
	record := tape.NewRecorder("web", nil)
	u, _ := url.Parse(address)
	through := &wire.HTTP{Tape: record, Headers: map[string]string{"X-Key": "secret"}, Home: u.Scheme + "://" + u.Host}
	w, err := InFront(t.Context(), "127.0.0.1:0", address, through, record)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.Close)
	return w, record
}

func send(t *testing.T, method, address, body string, headers map[string]string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, address, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if h := headers["Host"]; h != "" {
		req.Host = h
	}
	alone := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := alone.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res, string(b)
}

func TestAServerWithAnAddressHearsTheClient(t *testing.T) {
	const question, answer = "{\"jsonrpc\":\"2.0\",  \"id\":1,\"method\":\"ping\"}", "{\"jsonrpc\":\"2.0\",\t\"id\":1,\"result\":{\"new\":true}}\n"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if string(body) != question || r.Header.Get("X-Key") != "secret" || r.URL.RawQuery != "token=secret" || r.Header.Get("Mcp-Session-Id") != "abc" || "http://"+r.Host != r.Header.Get("X-Expected") {
			t.Errorf("the server heard %q at %s%s with %v", body, r.Host, r.URL, r.Header)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Mcp-Session-Id", "abc")
		_, _ = io.WriteString(w, answer)
	}))
	defer server.Close()
	w, record := inFront(t, server.URL+"/mcp?token=secret")
	if strings.Contains(w.Address, "secret") || !strings.HasSuffix(w.Address, "/mcp") {
		t.Errorf("the client gets the address %s", w.Address)
	}
	res, said := send(t, "POST", w.Address, question, map[string]string{"Mcp-Session-Id": "abc", "Origin": "http://localhost:6274", "X-Expected": server.URL})
	if said != answer || res.Header.Get("Mcp-Session-Id") != "abc" {
		t.Errorf("the client heard %q with %v", said, res.Header)
	}
	var all strings.Builder
	_ = tape.Write(&all, record.Header(), record.Entries())
	if strings.Contains(all.String(), "secret") {
		t.Errorf("there is a secret in the tape:\n%s", all.String())
	}
	if x := tape.Exchanges(record.Entries()); len(x) != 1 || string(x[0].Said.Result) != `{"new":true}` {
		t.Errorf("the tape has %+v", x)
	}
}

func TestAnEventArrivesBeforeTheNextOne(t *testing.T) {
	next := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"jsonrpc\":\"2.0\",\"method\":\"one\"}\n\n")
		w.(http.Flusher).Flush()
		<-next
	}))
	defer server.Close()
	defer close(next)
	w, record := inFront(t, server.URL)
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, w.Address, nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b := make([]byte, 100)
	if n, _ := res.Body.Read(b); !strings.Contains(string(b[:n]), "one") {
		t.Errorf("the client heard %q", b[:n])
	}
	if e := record.Entries(); e[len(e)-1].Parse().Method != "one" {
		t.Errorf("the tape ends with %+v", e[len(e)-1])
	}
}

func TestTwoClientsCanUseTheSameNumber(t *testing.T) {
	first := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m := tape.Entry{Msg: func() []byte { b, _ := io.ReadAll(r.Body); return b }()}.Parse()
		if m.Method == "slow" {
			<-first
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"jsonrpc":"2.0","id":1,"result":{"to":"`+m.Method+`"}}`)
	}))
	defer server.Close()
	w, record := inFront(t, server.URL)
	done := make(chan struct{})
	go func() {
		defer close(done)
		send(t, "POST", w.Address, `{"jsonrpc":"2.0","id":1,"method":"slow"}`, nil)
	}()
	for record.Len() < 2 { // the note, and the slow question
		time.Sleep(time.Millisecond)
	}
	send(t, "POST", w.Address, `{"jsonrpc":"2.0","id":1,"method":"quick"}`, nil)
	close(first)
	<-done
	x := tape.Exchanges(record.Entries())
	if len(x) != 2 {
		t.Fatalf("the tape has %+v", x)
	}
	for _, x := range x {
		if string(x.Said.Result) != `{"to":"`+x.Asked.Method+`"}` {
			t.Errorf("%s got the answer %s", x.Asked.Method, x.Said.Result)
		}
	}
}

func TestOnlyThisComputerComesIn(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	w, record := inFront(t, server.URL+"/mcp")
	for _, headers := range []map[string]string{{"Origin": "https://evil.example"}, {"Origin": "null"}, {"Host": "evil.example"}, {"Sec-Fetch-Site": "cross-site"}} {
		if res, _ := send(t, "POST", w.Address, "{}", headers); res.StatusCode != http.StatusForbidden {
			t.Errorf("with %v it says %s", headers, res.Status)
		}
	}
	if record.Len() != 1 {
		t.Errorf("the server heard %+v", record.Entries()[1:])
	}
	for _, at := range []string{"0.0.0.0:0", ":0", "example.com:80", "here"} {
		if _, err := InFront(context.Background(), at, server.URL, nil, record); err == nil {
			t.Errorf("it listens at %s", at)
		}
	}
}

func TestARedirectToTheSameServerStaysHere(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", server.URL+"/mcp/")
		w.WriteHeader(http.StatusTemporaryRedirect)
	}))
	defer server.Close()
	w, _ := inFront(t, server.URL+"/mcp")
	if res, _ := send(t, "POST", w.Address, "{}", nil); res.Header.Get("Location") != w.Address+"/" {
		t.Errorf("the client is sent to %s, and not to %s/", res.Header.Get("Location"), w.Address)
	}
}
