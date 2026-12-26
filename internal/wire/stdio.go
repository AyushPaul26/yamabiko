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

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Joaopedroaquino/yamabiko/internal/tape"
)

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
	heard, speak := io.Pipe()
	deaf := false
	// Only messages go on: a server that prints something else is wrong, but that is a reason to show it,
	// and not a reason to stop listening.
	out := func(line []byte) {
		if !Hear(s.Tape, tape.Server, line) || deaf {
			return
		}
		if _, err := speak.Write(line); err != nil {
			deaf = true // nobody reads any more, but what is left to say still goes to the tape
		}
	}
	s.Tape.Say(tape.Note, "starting "+s.Command)
	program, err := Start(cmd, out, func(line []byte) { HearLog(s.Tape, line) }, func(err error) {
		s.Tape.Say(tape.Note, "stopped "+s.Command+": "+how(err))
		_ = speak.Close()
	})
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, fmt.Errorf("there is no program called %s in the PATH", s.Command)
		}
		return nil, fmt.Errorf("%s did not start: %w", s.Command, err)
	}
	return (&mcp.IOTransport{Reader: heard, Writer: &mouth{program: program, tape: s.Tape}, MaxLineLength: -1}).Connect(ctx)
}

func how(err error) string {
	if err == nil {
		return "exit status 0"
	}
	return err.Error()
}

// HearLog records a line of the log of a server.
func HearLog(t *tape.Recorder, line []byte) {
	t.Say(tape.Stderr, string(bytes.TrimRight(line, "\r\n")))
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

// mouth is the input of a server that runs here. Closing it ends the server.
type mouth struct {
	program *Program
	tape    *tape.Recorder
	part    []byte
}

func (m *mouth) Write(b []byte) (int, error) {
	m.part = append(m.part, b...)
	for {
		end := bytes.IndexByte(m.part, '\n')
		if end < 0 {
			break
		}
		Hear(m.tape, tape.Client, m.part[:end])
		m.part = m.part[end+1:]
	}
	return m.program.In.Write(b)
}

func (m *mouth) Close() error {
	m.program.Close()
	return nil
}
