// Package listen stands between a client and a server, and writes down what they say.
//
// The client starts Yamabiko instead of the server, and does not notice. Every byte goes through as it
// came, also the wrong ones, because hiding a mistake would be one.
package listen

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"

	"github.com/Joaopedroaquino/yamabiko/internal/tape"
	"github.com/Joaopedroaquino/yamabiko/internal/wire"
)

// Streams are the ones of the client.
type Streams struct {
	In       io.Reader
	Out, Err io.Writer
}

// Between runs a server until one of the two leaves. The number is the exit code of the server.
func Between(ctx context.Context, command []string, with Streams, t *tape.Recorder) (int, error) {
	cmd := exec.Command(command[0], command[1:]...) //nolint:noctx // when the client says stop, the server can still say goodbye
	// A line is recorded before it goes on, so that a question is always before its answer.
	pass := func(to io.Writer, record func(line []byte)) func([]byte) {
		return func(line []byte) {
			record(line)
			_, _ = to.Write(line)
		}
	}
	var left error
	server, err := wire.Start(cmd,
		pass(with.Out, func(line []byte) { wire.Hear(t, tape.Server, line) }),
		pass(with.Err, func(line []byte) { wire.HearLog(t, line) }),
		func(err error) { left = err })
	if err != nil {
		return 1, fmt.Errorf("%s did not start: %w", command[0], err)
	}
	// The client can wait forever, so nobody waits for it.
	go func() {
		wire.EachLine(with.In, pass(server.In, func(line []byte) { wire.Hear(t, tape.Client, line) }))
		_ = server.In.Close()
	}()
	select {
	case <-server.Gone():
	case <-ctx.Done():
		server.Close()
	}
	t.Say(tape.Note, "stopped: "+cmd.ProcessState.String())
	if exit, ok := errors.AsType[*exec.ExitError](left); ok {
		return max(exit.ExitCode(), 1), nil
	}
	return 0, left
}
