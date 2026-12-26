package client

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"

	"github.com/Joaopedroaquino/yamabiko/internal/tape"
	"github.com/Joaopedroaquino/yamabiko/internal/wire"
)

const thanks = `<!doctype html><meta charset="utf-8"><title>Yamabiko</title>
<body style="font:16px system-ui;display:grid;place-items:center;height:90vh"><p>Done. You can close this page.</p>`

// back is where the browser comes back to. The port has to be known before the login starts, and must
// be free only while it happens. Servers accept any port of this computer (RFC 8252).
const back = "127.0.0.1:47822"

// login asks for an account when a server says 401. What it gets lives as long as the conversation, and is
// never written down.
func login(record *tape.Recorder, browse func(string)) (auth.OAuthHandler, error) {
	address := "http://" + back + "/callback"
	return auth.NewAuthorizationCodeHandler(&auth.AuthorizationCodeHandlerConfig{
		RedirectURL: address,
		DynamicClientRegistrationConfig: &auth.DynamicClientRegistrationConfig{Metadata: &oauthex.ClientRegistrationMetadata{
			ClientName:              "Yamabiko",
			ClientURI:               "https://github.com/Joaopedroaquino/yamabiko",
			RedirectURIs:            []string{address},
			GrantTypes:              []string{"authorization_code", "refresh_token"},
			ResponseTypes:           []string{"code"},
			TokenEndpointAuthMethod: "none",
		}},
		AuthorizationCodeFetcher: func(ctx context.Context, args *auth.AuthorizationArgs) (*auth.AuthorizationResult, error) {
			page, err := url.Parse(args.URL)
			if err != nil {
				return nil, err
			}
			return wait(ctx, page.Query().Get("state"), func() { browse(args.URL) })
		},
		Client: &http.Client{Timeout: 30 * time.Second, Transport: &wire.HTTP{Tape: record, Private: true}},
	})
}

// wait opens a page, and waits until the browser comes back with a code. Any page can send the browser
// here, so only the one that knows the state counts.
func wait(ctx context.Context, state string, open func()) (*auth.AuthorizationResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", back)
	if err != nil {
		return nil, errors.New("another login is open. Finish it, or close it, and try again")
	}
	type said struct {
		result *auth.AuthorizationResult
		err    error
	}
	came := make(chan said, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("state") != state {
			http.Error(w, "This is not the login that Yamabiko waits for.", http.StatusBadRequest)
			return
		}
		s := said{result: &auth.AuthorizationResult{Code: q.Get("code"), State: q.Get("state"), Iss: q.Get("iss")}}
		if q.Get("code") == "" {
			s = said{err: errors.New("the login was refused: " + q.Get("error"))}
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(thanks))
		select {
		case came <- s:
		default: // somebody loaded the page again
		}
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = server.Serve(listener) }()
	defer func() { _ = server.Close() }()
	open()
	select {
	case s := <-came:
		time.Sleep(200 * time.Millisecond) // so that the page arrives before the door closes
		return s.result, s.err
	case <-ctx.Done():
		return nil, errors.New("nobody finished the login")
	}
}
