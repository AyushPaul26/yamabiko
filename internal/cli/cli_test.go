package cli

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Joaopedroaquino/yamabiko/internal/teahouse"
)

// When a test starts itself as a server, it is yamabiko.
func TestMain(m *testing.M) {
	if os.Getenv("BE_YAMABIKO") != "" {
		os.Exit(Run(context.Background(), os.Args[1:], Streams{In: os.Stdin, Out: os.Stdout, Err: os.Stderr}))
	}
	os.Exit(m.Run())
}

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, err bytes.Buffer
	code := Run(t.Context(), args, Streams{In: strings.NewReader(""), Out: &out, Err: &err})
	return code, out.String(), err.String()
}

func self(t *testing.T) string {
	t.Helper()
	t.Setenv("BE_YAMABIKO", "1")
	t.Setenv("GORACE", "atexit_sleep_ms=0") // with -race, each program waits a second before it leaves
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLookShowsWhatAServerHas(t *testing.T) {
	code, out, _ := run(t, "look", "--", teahouse.Path(t))
	for _, want := range []string{"teahouse 1.0.0", "search_menu", "teahouse://tea/{name}", "recommend"} {
		if !strings.Contains(out, want) {
			t.Errorf("%s is not in\n%s", want, out)
		}
	}
	if code != 0 {
		t.Errorf("it exits with %d", code)
	}
}

func TestTheExitCodeSaysWhatHappened(t *testing.T) {
	tea := teahouse.Path(t)
	for name, c := range map[string]struct {
		code int
		args []string
	}{
		"a good call":        {0, []string{"call", "search_menu", "--", tea}},
		"a tool fails":       {1, []string{"call", "smash_cups", "--", tea}},
		"options at the end": {0, []string{"call", "search_menu", `{"kind":"green"}`, "--protocol", "2025-11-25", "--", tea}},
		"help":               {0, []string{"look", "--help"}},
		"no such tool":       {1, []string{"call", "nothing", "--", tea}},
		"no such server":     {2, []string{"call", "a", "--", "this-does-not-exist"}},
		"not JSON":           {2, []string{"call", "a", "{", "--", tea}},
		"no server":          {2, []string{"look"}},
		"no such option":     {2, []string{"look", "--fast", "--", tea}},
		"no such command":    {2, []string{"dance"}},
	} {
		t.Run(name, func(t *testing.T) {
			if code, _, err := run(t, c.args...); code != c.code || (code == 2 && err == "") {
				t.Errorf("it exits with %d, and says %q", code, err)
			}
		})
	}
}

func TestATapeOfAnotherClientBecomesAServerAndATest(t *testing.T) {
	me, tea := self(t), teahouse.Path(t)
	t.Setenv("YAMABIKO_HOME", t.TempDir())

	// Somebody talks to the teahouse, and Yamabiko is in the middle.
	if code, _, err := run(t, "call", "search_menu", `{"kind":"black"}`, "--", me, "listen", "--name", "a b/c", "--", tea); code != 0 {
		t.Fatalf("with a listener it exits with %d: %s", code, err)
	}
	tapes, _ := filepath.Glob(filepath.Join(os.Getenv("YAMABIKO_HOME"), "tapes", "*-a-b-c.jsonl"))
	if len(tapes) != 1 {
		t.Fatalf("the tapes are %v", tapes)
	}
	if info, _ := os.Stat(tapes[0]); info.Mode().Perm()&0o077 != 0 && os.PathSeparator == '/' {
		t.Errorf("others can read the tape: %v", info.Mode())
	}

	// The tape answers without the teahouse, to old and new clients.
	for _, protocol := range []string{"2025-06-18", "2026-07-28"} {
		code, out, err := run(t, "call", "--protocol", protocol, "search_menu", `{"kind":"black"}`, "--", me, "echo", tapes[0])
		if code != 0 || !strings.Contains(out, "Wakoucha") {
			t.Errorf("in %s the echo exits with %d: %s%s", protocol, code, out, err)
		}
	}
	if code, _, err := run(t, "call", "search_menu", `{"kind":"green"}`, "--", me, "echo", tapes[0]); code != 1 || !strings.Contains(err, "never heard") {
		t.Errorf("for a new question it exits with %d: %s", code, err)
	}

	// And it is a test.
	if code, out, _ := run(t, "check", tapes[0], "--", tea); code != 0 || !strings.Contains(out, "1 the same, 0 different") {
		t.Errorf("the check exits with %d: %s", code, out)
	}
	b, _ := os.ReadFile(tapes[0])
	changed := filepath.Join(t.TempDir(), "changed.jsonl")
	if err := os.WriteFile(changed, bytes.ReplaceAll(b, []byte("Wakoucha"), []byte("Darjeeling")), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, _ := run(t, "check", changed, "--", tea)
	if code != 1 || !strings.Contains(out, "structuredContent.teas[0].name") || !strings.Contains(out, `was "Darjeeling"`) {
		t.Errorf("a changed name exits with %d: %s", code, out)
	}
	if code, out, _ := run(t, "check", "--shape", changed, "--", tea); code != 0 {
		t.Errorf("the same shape exits with %d: %s", code, out)
	}
	if code, out, _ := run(t, "check", "--ignore", "structuredContent.teas[*].name", "--ignore", "content[*].text", changed, "--", tea); code != 0 {
		t.Errorf("what is ignored exits with %d: %s", code, out)
	}
}

func TestItListensToAServerWithAnAddress(t *testing.T) {
	path := filepath.Join(t.TempDir(), "web.jsonl")
	ctx, stop := context.WithCancel(t.Context())
	says, err := io.Pipe()
	done := make(chan int, 1)
	go func() {
		done <- Run(ctx, []string{"listen", "--at", "127.0.0.1:0", "--tape", path, "--", teahouse.Web(t)}, Streams{In: strings.NewReader(""), Out: io.Discard, Err: err})
		_ = err.Close()
	}()
	lines := bufio.NewReader(says)
	_, _ = lines.ReadString('\n')
	address, _ := lines.ReadString('\n')
	go func() { _, _ = io.Copy(io.Discard, lines) }()

	for _, protocol := range []string{"2025-06-18", "2026-07-28"} {
		if code, out, err := run(t, "call", "search_menu", `{"kind":"black"}`, "--protocol", protocol, "--", strings.TrimSpace(address)); code != 0 || !strings.Contains(out, "Wakoucha") {
			t.Errorf("in %s it exits with %d: %s%s", protocol, code, out, err)
		}
	}
	stop()
	if code := <-done; code != 0 {
		t.Errorf("after Ctrl C it exits with %d", code)
	}
	if code, out, err := run(t, "check", path, "--", teahouse.Path(t)); code != 0 || !strings.Contains(out, "2 the same, 0 different") {
		t.Errorf("the check exits with %d: %s%s", code, out, err)
	}
	if code, _, err := run(t, "listen", "--at", "0.0.0.0:0", "--tape", path, "--", "http://127.0.0.1:1/mcp"); code != 2 || !strings.Contains(err, "not a place on this computer") {
		t.Errorf("for everybody it exits with %d: %s", code, err)
	}
}

func TestATapeWrittenByHandIsAServer(t *testing.T) {
	me := self(t)
	path := filepath.Join(t.TempDir(), "mine.jsonl")
	err := os.WriteFile(path, []byte(`{"yamabiko":1,"name":"mine"}
{"from":"client","msg":{"id":1,"method":"tools/list"}}
{"from":"server","msg":{"id":1,"result":{"tools":[{"name":"fly","inputSchema":{"type":"object"}}]}}}
{"from":"client","msg":{"id":2,"method":"tools/call","params":{"name":"fly"}}}
{"from":"server","msg":{"id":2,"error":{"code":-32000,"message":"no wings"}}}
`), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if code, out, _ := run(t, "look", "--", me, "echo", path); code != 0 || !strings.Contains(out, "fly") {
		t.Errorf("it exits with %d: %s", code, out)
	}
	if code, _, err := run(t, "call", "fly", "--", me, "echo", path); code != 1 || !strings.Contains(err, "no wings") {
		t.Errorf("it exits with %d: %s", code, err)
	}
}
