package client

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Joaopedroaquino/yamabiko/internal/tape"
)

const hello = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"a","version":"1"}}}`

func post(t *testing.T, ctx context.Context, through http.RoundTripper, address string, headers map[string]string) (int, string) { //nolint:revive // a test has its t first
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, address, strings.NewReader(hello))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := through.RoundTrip(req)
	if err != nil {
		return 0, err.Error()
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func TestSomebodyElsesClientDoesNotSeeTheLogin(t *testing.T) {
	web := guarded(t)
	record := tape.NewRecorder("guarded", nil)
	var pages atomic.Int32
	through, err := Through(t.Context(), web.URL, nil, record, func(address string) {
		pages.Add(1)
		go func() { // the browser of the person
			req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, address, nil)
			if res, err := http.DefaultClient.Do(req); err == nil {
				_ = res.Body.Close()
			}
		}()
	})
	if err != nil {
		t.Fatal(err)
	}
	var both sync.WaitGroup
	for range 3 {
		both.Go(func() {
			if code, said := post(t, t.Context(), through, web.URL+"/mcp", nil); code != 200 || !strings.Contains(said, "guarded") {
				t.Errorf("the client heard %d %s", code, said)
			}
		})
	}
	both.Wait()
	if n := pages.Load(); n != 1 {
		t.Errorf("the person saw %d pages", n)
	}
	var all strings.Builder
	_ = tape.Write(&all, record.Header(), record.Entries())
	if strings.Contains(all.String(), "secret") {
		t.Errorf("there is a secret in the tape:\n%s", all.String())
	}
}

func TestAClientWithItsOwnLoginKeepsIt(t *testing.T) {
	web := guarded(t)
	through, err := Through(t.Context(), web.URL, nil, tape.NewRecorder("guarded", nil), func(string) { t.Error("it opened a page") })
	if err != nil {
		t.Fatal(err)
	}
	for token, want := range map[string]int{"secret-token": 200, "old": 401} {
		if code, said := post(t, t.Context(), through, web.URL+"/mcp", map[string]string{"Authorization": "Bearer " + token}); code != want {
			t.Errorf("with %s the client heard %d %s", token, code, said)
		}
	}
}

func TestALoginThatFailsSaysWhy(t *testing.T) {
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) }))
	defer web.Close()
	through, err := Through(t.Context(), web.URL, nil, tape.NewRecorder("closed", nil), func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	if code, said := post(t, t.Context(), through, web.URL+"/mcp", nil); code != 0 || !strings.Contains(said, "the login did not work") {
		t.Errorf("the client heard %d %s", code, said)
	}
}
