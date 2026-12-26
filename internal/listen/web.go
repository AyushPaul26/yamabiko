package listen

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/Joaopedroaquino/yamabiko/internal/tape"
)

// Port is where a client finds Yamabiko, if nobody chose another. It does not change, because people
// write it in the configuration of a client.
const Port = 47823

// Web stands in front of a server that has an address.
type Web struct {
	// Address is the one to give to the client.
	Address string
	server  *http.Server
	tape    *tape.Recorder
}

// InFront opens an address on this computer, and what arrives there goes to the server. Through is how to
// reach it, and it is what writes the tape.
//
// The messages go through as they came. Around them, three things change: the name of the host, the
// compression, which is not asked for so that the tape can be read, and a redirect to the same server,
// which would take the client away from here.
func InFront(ctx context.Context, at, address string, through http.RoundTripper, t *tape.Recorder) (*Web, error) {
	server, err := url.Parse(address)
	if err != nil || (server.Scheme != "http" && server.Scheme != "https") || server.Host == "" {
		return nil, errors.New("the address has to start with http:// or https://")
	}
	if host, _, err := net.SplitHostPort(at); err != nil || !isHere(host) {
		return nil, fmt.Errorf("%s is not a place on this computer, as in 127.0.0.1:%d", at, Port)
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", at)
	if err != nil {
		return nil, fmt.Errorf("it is not possible to listen at %s: %w", at, err)
	}
	here := &url.URL{Scheme: "http", Host: listener.Addr().String()}
	proxy := &httputil.ReverseProxy{
		Transport:     through,
		FlushInterval: -1, // an event is news only when it arrives
		ErrorLog:      log.New(io.Discard, "", 0),
		Rewrite: func(r *httputil.ProxyRequest) {
			r.Out.URL.Scheme, r.Out.URL.Host, r.Out.URL.User, r.Out.Host = server.Scheme, server.Host, server.User, server.Host
			if r.In.URL.Path == server.Path && server.RawQuery != "" { // it can be a key, so the client does not have it
				r.Out.URL.RawQuery = strings.TrimSuffix(server.RawQuery+"&"+r.In.URL.RawQuery, "&")
			}
			r.Out.Header.Del("Accept-Encoding")
		},
		ModifyResponse: func(r *http.Response) error {
			if to, err := r.Location(); err == nil && to.Scheme == server.Scheme && to.Host == server.Host {
				to.Scheme, to.Host, to.User = here.Scheme, here.Host, nil
				r.Header.Set("Location", to.String())
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			http.Error(w, "yamabiko: "+err.Error(), http.StatusBadGateway)
		},
	}
	w := &Web{Address: here.JoinPath(server.EscapedPath()).String(), tape: t}
	w.server = &http.Server{Handler: onlyFromHere(proxy), ReadHeaderTimeout: 10 * time.Second, ErrorLog: proxy.ErrorLog}
	t.Say(tape.Note, "listening at "+w.Address)
	go func() { _ = w.server.Serve(listener) }()
	return w, nil
}

// Close stops listening. A conversation that is open ends there.
func (w *Web) Close() {
	_ = w.server.Close()
	w.tape.Say(tape.Note, "stopped listening")
}

// onlyFromHere refuses a page of the internet that tries to use the browser of the person. Yamabiko may
// add a password on the way, so whoever gets in could do what the person can. A page that asks for an image
// has no Origin, but the browser still says that it comes from another site.
func onlyFromHere(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		from, err := url.Parse(origin)
		if !isHere(nameIn(r.Host)) || (origin != "" && (err != nil || !isHere(from.Hostname()))) ||
			r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "yamabiko only listens to this computer", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func nameIn(host string) string { return (&url.URL{Host: host}).Hostname() }

func isHere(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || (ip != nil && ip.IsLoopback())
}
