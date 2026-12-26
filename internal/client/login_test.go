package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Joaopedroaquino/yamabiko/internal/tape"
)

// guarded is a server that wants a login, and the place that gives it.
func guarded(t *testing.T) *httptest.Server {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "guarded", Version: "1"}, nil)
	inner := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true})
	mux := http.NewServeMux()
	web := httptest.NewServer(mux)
	t.Cleanup(web.Close)
	say := func(status int, v any) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(v)
		}
	}
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret-token" {
			w.Header().Set("WWW-Authenticate", `Bearer resource_metadata="`+web.URL+`/.well-known/oauth-protected-resource/mcp"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		inner.ServeHTTP(w, r)
	})
	mux.Handle("/.well-known/oauth-protected-resource/mcp", say(200, map[string]any{
		"resource": web.URL + "/mcp", "authorization_servers": []string{web.URL},
	}))
	mux.Handle("/.well-known/oauth-authorization-server", say(200, map[string]any{
		"issuer": web.URL, "authorization_endpoint": web.URL + "/authorize", "token_endpoint": web.URL + "/token",
		"registration_endpoint": web.URL + "/register", "response_types_supported": []string{"code"},
		"code_challenge_methods_supported": []string{"S256"}, "token_endpoint_auth_methods_supported": []string{"none"},
	}))
	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		var asked map[string]any
		_ = json.NewDecoder(r.Body).Decode(&asked)
		asked["client_id"] = "yamabiko-1"
		say(201, asked)(w, r)
	})
	mux.HandleFunc("/authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("code_challenge") == "" || q.Get("client_id") != "yamabiko-1" {
			t.Errorf("the login asked with %v", q)
		}
		http.Redirect(w, r, q.Get("redirect_uri")+"?"+url.Values{"code": {"secret-code"}, "state": {q.Get("state")}}.Encode(), http.StatusFound)
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("code") != "secret-code" || r.FormValue("code_verifier") == "" {
			t.Errorf("the token was asked with %v", r.Form)
		}
		say(200, map[string]any{"access_token": "secret-token", "token_type": "Bearer", "expires_in": 3600})(w, r)
	})
	return web
}

func TestALoginHappensInTheBrowserAndIsNotInTheTape(t *testing.T) {
	web := guarded(t)
	s := connect(t, Target{URL: web.URL + "/mcp"}, Options{Browse: func(address string) {
		go func() { // the browser of the person
			req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, address, nil)
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Error(err)
				return
			}
			defer func() { _ = res.Body.Close() }()
			if page, _ := io.ReadAll(res.Body); !strings.Contains(string(page), "You can close this page") {
				t.Errorf("the person sees %s", page)
			}
		}()
	}})
	if s.Info.Name != "guarded" {
		t.Errorf("it connected to %+v", s.Info)
	}
	var all strings.Builder
	if err := tape.Write(&all, s.Tape.Header(), s.Tape.Entries()); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(all.String(), "secret") {
		t.Errorf("there is a secret in the tape:\n%s", all.String())
	}
	if !strings.Contains(all.String(), web.URL+"/token") {
		t.Error("the steps of the login are not in the tape")
	}
}

func TestAPageThatIsNotTheLoginIsIgnored(t *testing.T) {
	get := func(query string) int {
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+back+"/callback?"+query, nil)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return 0
		}
		_ = res.Body.Close()
		return res.StatusCode
	}
	result, err := wait(t.Context(), "mine", func() {
		go func() {
			if code := get("code=bad&state=other"); code != http.StatusBadRequest {
				t.Errorf("for another state it says %d", code)
			}
			get("code=good&state=mine")
		}()
	})
	if err != nil || result.Code != "good" {
		t.Errorf("the login has %+v, %v", result, err)
	}
}
