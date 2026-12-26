// Package wire is the two ways to reach a server, with somebody listening.
//
// It listens below the MCP library, to the bytes. So a tape has what the server really said, also when
// the library would not accept it.
package wire

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Joaopedroaquino/yamabiko/internal/tape"
)

// patience is how long a server has to leave, each time that it is asked in a stronger way.
const patience = 2 * time.Second

// Stdio starts a program and talks to its standard input and output.
type Stdio struct {
	Command string
	Args    []string
	Env     []string
	Dir     string
	Tape    *tape.Recorder
}

// Connect implements [mcp.Transport].
func (s *Stdio) Connect(ctx context.Context) (mcp.Connection, error) {
	cmd := exec.Command(s.Command, s.Args...) //nolint:noctx // Close ends it, in the order that the protocol asks
	cmd.Env, cmd.Dir = s.Env, s.Dir
	ownGroup(cmd)
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	logs, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, fmt.Errorf("there is no program called %s in the PATH", s.Command)
		}
		return nil, fmt.Errorf("%s did not start: %w", s.Command, err)
	}
	s.Tape.Say(tape.Note, "started "+s.Command)

	heard, speak := io.Pipe()
	var reading sync.WaitGroup
	reading.Go(func() {
		listen(out, s.Tape, speak)
	})
	reading.Go(func() {
		EachLine(logs, func(line []byte) { s.Tape.Say(tape.Stderr, strings.TrimRight(string(line), "\r\n")) })
	})
	p := &process{cmd: cmd, in: in, tape: s.Tape, gone: make(chan struct{})}
	go func() {
		reading.Wait() // the pipes have to be empty before Wait closes them
		err := cmd.Wait()
		s.Tape.Say(tape.Note, "stopped "+s.Command+": "+how(err))
		_ = speak.Close()
		close(p.gone)
	}()
	return (&mcp.IOTransport{Reader: heard, Writer: p, MaxLineLength: -1}).Connect(ctx)
}

func how(err error) string {
	if err == nil {
		return "exit status 0"
	}
	return err.Error()
}

// listen records each line of a server. Only messages go on: a server that prints something else is
// wrong, but that is a reason to show it, and not a reason to stop listening.
func listen(from io.Reader, t *tape.Recorder, to io.Writer) {
	deaf := false
	EachLine(from, func(line []byte) {
		if !Hear(t, tape.Server, line) || deaf {
			return
		}
		if _, err := to.Write(line); err != nil {
			deaf = true // nobody reads any more, but what is left to say still goes to the tape
		}
	})
}

// Hear records a line. It is false when the line is not a message.
func Hear(t *tape.Recorder, from tape.Voice, line []byte) bool {
	text := bytes.TrimSpace(line)
	if len(text) == 0 {
		return false
	}
	e := entry(from, text)
	t.Add(e)
	return e.Msg != nil
}

// entry decides if some bytes are a message or something else, such as a log or a page that says 502.
func entry(from tape.Voice, b []byte) tape.Entry {
	b = bytes.TrimSpace(b)
	var m struct {
		Version string `json:"jsonrpc"`
	}
	batch := bytes.HasPrefix(b, []byte("[")) && json.Valid(b) // until 2025-03-26, a few could go together
	if batch || (json.Unmarshal(b, &m) == nil && m.Version == "2.0") {
		return tape.Entry{From: from, Msg: bytes.Clone(b)}
	}
	return tape.Entry{From: from, Text: string(b)}
}

// EachLine calls do with every line until there are no more, also the last one if it does not end.
func EachLine(from io.Reader, do func(line []byte)) {
	lines := bufio.NewReader(from)
	for {
		line, err := lines.ReadBytes('\n')
		if len(line) > 0 {
			do(line)
		}
		if err != nil {
			return
		}
	}
}

// process is the input of a server that runs here. Closing it ends the server.
type process struct {
	cmd  *exec.Cmd
	in   io.WriteCloser
	tape *tape.Recorder
	gone chan struct{}
	part []byte
	once sync.Once
}

func (p *process) Write(b []byte) (int, error) {
	p.part = append(p.part, b...)
	for {
		end := bytes.IndexByte(p.part, '\n')
		if end < 0 {
			break
		}
		Hear(p.tape, tape.Client, p.part[:end])
		p.part = p.part[end+1:]
	}
	return p.in.Write(b)
}

// Close asks the server to leave: first by ending its input, then with a signal, then by force.
func (p *process) Close() error {
	p.once.Do(func() {
		_ = p.in.Close()
		for _, harder := range []func(*exec.Cmd){interrupt, kill} {
			select {
			case <-p.gone:
				return
			case <-time.After(patience):
				harder(p.cmd)
			}
		}
		<-p.gone
	})
	return nil
}
