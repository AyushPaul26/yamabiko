package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Joaopedroaquino/yamabiko/internal/client"
	"github.com/Joaopedroaquino/yamabiko/internal/home"
	"github.com/Joaopedroaquino/yamabiko/internal/listen"
	"github.com/Joaopedroaquino/yamabiko/internal/project"
)

// ports is how many servers with an address can be listened to at the same time.
const ports = 10

// Listened is what to write in another client, so that Yamabiko hears it.
type Listened struct {
	Server project.Server `json:"server"`
	// Tape is what is being written, for a server with an address. With a command, the client starts
	// Yamabiko, and then there is a tape.
	Tape    string   `json:"tape,omitempty"`
	Missing []string `json:"missing,omitempty"`
}

type listening struct {
	Listened
	stop func()
}

// Listen gets ready for another client to talk to a server of a project.
func (e *Engine) Listen(path, name string) (Listened, error) {
	written, server, missing, err := e.server(path, name)
	if err != nil {
		return Listened{}, err
	}
	if server.URL == "" {
		return e.instead(path, name, written)
	}
	if len(missing) > 0 {
		return Listened{Missing: missing}, nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	key := path + "\n" + name
	if l := e.listening[key]; l != nil {
		return l.Listened, nil
	}
	record, file, err := home.Record("", name)
	if err != nil {
		return Listened{}, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	undo := func(err error) error {
		cancel()
		return errors.Join(err, file.Close(), os.Remove(file.Name()))
	}
	through, err := client.Through(ctx, server.URL, server.Headers, record, func(url string) { e.emit("browse", browseEvent{url}) })
	if err != nil {
		return Listened{}, undo(err)
	}
	var web *listen.Web
	for i := range ports {
		if web, err = listen.InFront(ctx, fmt.Sprintf("127.0.0.1:%d", listen.Port+i), server.URL, through, record); err == nil {
			break
		}
	}
	if err != nil {
		return Listened{}, undo(err)
	}
	l := &listening{
		Listened: Listened{Server: project.Server{Type: "http", URL: web.Address}, Tape: file.Name()},
		stop:     func() { cancel(); web.Close(); _ = file.Close() },
	}
	e.listening[key] = l
	return l.Listened, nil
}

// instead is the command that a client runs instead of the one of the server.
func (e *Engine) instead(path, name string, s project.Server) (Listened, error) {
	if s.Command == "" {
		return Listened{}, errors.New("this server has no command and no address")
	}
	self, err := os.Executable()
	if err != nil {
		return Listened{}, err
	}
	command := s.Command
	if strings.ContainsAny(command, `/\`) && !filepath.IsAbs(command) && !strings.Contains(command, "${") {
		// The other client starts from another folder.
		command = filepath.Join(filepath.Dir(path), s.Cwd, command)
	}
	args := append([]string{"listen", "--name", name, "--", command}, s.Args...)
	return Listened{Server: project.Server{Command: self, Args: args, Env: s.Env, Cwd: s.Cwd}}, nil
}

// StopListening closes the address. The tape stays.
func (e *Engine) StopListening(path, name string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	key := path + "\n" + name
	if l := e.listening[key]; l != nil {
		l.stop()
		delete(e.listening, key)
	}
}
