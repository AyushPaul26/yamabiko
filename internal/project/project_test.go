package project

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func file(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "mcp.json")
	if err := os.WriteFile(path, []byte(text), 0o640); err != nil { //nolint:gosec // to see that the mode stays
		t.Fatal(err)
	}
	return path
}

func TestChangingAServerLeavesTheRestAlone(t *testing.T) {
	path := file(t, `{"theme":"dark","mcpServers":{"zebra":{"command":"z"},"shop":{"timeout":5,"command":"old","args":["a"]},"apple":{"command":"a"}},"last":[1,2.50]}`)
	f, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Put("shop", Named{Name: "store", Server: Server{URL: "https://x.test/mcp?a=1&b=2"}}); err != nil {
		t.Fatal(err)
	}
	f.Remove("apple")
	if err := f.Write(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	want := `{
  "theme": "dark",
  "mcpServers": {
    "zebra": {
      "command": "z"
    },
    "store": {
      "timeout": 5,
      "type": "http",
      "url": "https://x.test/mcp?a=1&b=2"
    }
  },
  "last": [
    1,
    2.50
  ]
}
`
	if string(b) != want {
		t.Errorf("the file is\n%s", b)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o640 && os.PathSeparator == '/' {
		t.Errorf("the mode is now %v", info.Mode())
	}
}

func TestAServerThatMakesNoSenseIsRefused(t *testing.T) {
	f, err := Read(file(t, `{"mcpServers":{"a":{"command":"a"},"b":{"command":"b"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	for want, n := range map[string]Named{
		"needs a name":            {Server: Server{Command: "x"}},
		"another server called a": {Name: "a", Server: Server{Command: "x"}},
		"and not both":            {Name: "c", Server: Server{Command: "x", URL: "http://x"}},
		"a command or an address": {Name: "c"},
	} {
		if err := f.Put("b", n); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("for %+v it says %v", n, err)
		}
	}
}

func TestTheFilesOfOtherProgramsAreRead(t *testing.T) {
	f, err := Read(file(t, `{"servers":{"a":{"type":"stdio","command":"a"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if all, err := f.Servers(); err != nil || len(all) != 1 || all[0].Command != "a" {
		t.Errorf("VS Code has %+v, %v", all, err)
	}
	if _, err := Read(file(t, "{\n// a comment\n}")); err == nil {
		t.Error("a file with comments would lose them, and was accepted")
	}
}

func TestVariablesAreFilledAndTheMissingOnesNamed(t *testing.T) {
	s := Server{Command: "${BIN:-npx}", Args: []string{"--key=${KEY}"}, Env: map[string]string{"A": "${B}-${KEY}"}, URL: "$HOME"}
	got, missing := s.Fill(func(name string) (string, bool) { return "1", name == "KEY" })
	if got.Command != "npx" || got.Args[0] != "--key=1" || got.Env["A"] != "${B}-1" || got.URL != "$HOME" {
		t.Errorf("it is %+v", got)
	}
	if !slices.Equal(missing, []string{"B"}) || s.Args[0] != "--key=${KEY}" {
		t.Errorf("missing %v, and the first one is now %+v", missing, s)
	}
}

func TestTheTypeOfAServerStaysWhileItIsTrue(t *testing.T) {
	for was, c := range map[string]struct {
		to   Server
		want string
	}{
		`{"type":"stdio","command":"a"}`:       {Server{Command: "b"}, "stdio"},
		`{"type":"sse","url":"https://a"}`:     {Server{URL: "https://b"}, "sse"},
		`{"url":"https://a"}`:                  {Server{URL: "https://b"}, ""},
		`{"type":"stdio","command":"a","x":1}`: {Server{URL: "https://b"}, "http"},
		`{"type":"http","url":"https://a"}`:    {Server{Command: "b"}, ""},
	} {
		f, err := Read(file(t, `{"mcpServers":{"a":`+was+`}}`))
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Put("a", Named{Name: "a", Server: c.to}); err != nil {
			t.Fatal(err)
		}
		if s, _ := f.Server("a"); s.Type != c.want {
			t.Errorf("%s has now the type %q", was, s.Type)
		}
	}
}
