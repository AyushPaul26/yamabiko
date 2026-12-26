// Package listen stands between a client and a server, and writes down what they say.
//
// The client starts Yamabiko instead of the server, and does not notice. Every byte goes through as it
// came, also the wrong ones, because hiding a mistake would be one.
package listen

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"time"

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
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.WaitDelay = 5 * time.Second
	in, err := cmd.StdinPipe()
	if err != nil {
		return 1, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return 1, err
	}
	logs, err := cmd.StderrPipe()
	if err != nil {
		return 1, err
	}
	if err := cmd.Start(); err != nil {
		return 1, fmt.Errorf("%s did not start: %w", command[0], err)
	}
	// The client can wait forever, so nobody waits for it.
	go func() {
		pass(with.In, in, func(line []byte) { wire.Hear(t, tape.Client, line) })
		_ = in.Close()
	}()
	var saying sync.WaitGroup
	saying.Go(func() { pass(out, with.Out, func(line []byte) { wire.Hear(t, tape.Server, line) }) })
	saying.Go(func() {
		pass(logs, with.Err, func(line []byte) { t.Say(tape.Stderr, string(bytes.TrimRight(line, "\r\n"))) })
	})
	saying.Wait()
	err = cmd.Wait()
	t.Say(tape.Note, "stopped: "+cmd.ProcessState.String())
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return max(exit.ExitCode(), 1), nil
	}
	return 0, err
}

// pass records a line before it goes on, so that a question is always before its answer.
func pass(from io.Reader, to io.Writer, record func([]byte)) {
	wire.EachLine(from, func(line []byte) {
		record(line)
		_, _ = to.Write(line)
	})
}
