package listen

import (
	"bytes"
	"context"
	"io"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/Joaopedroaquino/yamabiko/internal/tape"
)

func TestEveryByteGoesThrough(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("there is no sh here")
	}
	const said = "hello\n{\"jsonrpc\":\"2.0\",  \"id\":1,\"result\":{}}\r\nno end"
	var out, logs bytes.Buffer
	record := tape.NewRecorder("cat", nil)
	code, err := Between(t.Context(), []string{sh, "-c", "cat; echo log >&2; exit 3"}, Streams{In: strings.NewReader(said), Out: &out, Err: &logs}, record)
	if err != nil || code != 3 {
		t.Errorf("it exits with %d, %v", code, err)
	}
	if out.String() != said || logs.String() != "log\n" {
		t.Errorf("the client heard %q and %q", out.String(), logs.String())
	}
	heard := map[tape.Voice]int{}
	for _, e := range record.Entries() {
		heard[e.From]++
	}
	if heard[tape.Client] != 3 || heard[tape.Server] != 3 || heard[tape.Stderr] != 1 {
		t.Errorf("the tape has %v", heard)
	}
}

// leaver is a server that leaves something behind, in a group of its own, with the output still open.
const leaver = "set -m; sleep 30 & echo here; "

func TestItEndsWhenTheServerLeavesSomethingBehind(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("there is no bash here")
	}
	forever, _ := io.Pipe()
	for name, c := range map[string]struct {
		script string
		stop   bool
		code   int
	}{
		"the server leaves":           {leaver + "exit 4", false, 4},
		"the client leaves":           {leaver + "cat >/dev/null", true, 0},
		"the server does not want to": {"trap '' TERM; " + leaver + "while true; do sleep 1; done", true, 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			said := make(chan string, 1)
			record := tape.NewRecorder("leaver", func(e tape.Entry) {
				if e.From == tape.Server {
					said <- e.Text
				}
			})
			done := make(chan int, 1)
			go func() {
				code, _ := Between(ctx, []string{bash, "-c", c.script}, Streams{In: forever, Out: io.Discard, Err: io.Discard}, record)
				done <- code
			}()
			if s := <-said; s != "here" {
				t.Errorf("it said %q", s)
			}
			if c.stop {
				stop()
			}
			select {
			case code := <-done:
				if code != c.code {
					t.Errorf("it exits with %d", code)
				}
			case <-time.After(12 * time.Second):
				t.Fatal("it does not end")
			}
		})
	}
}
