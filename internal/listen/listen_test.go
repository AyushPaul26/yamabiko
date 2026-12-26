package listen

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"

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
