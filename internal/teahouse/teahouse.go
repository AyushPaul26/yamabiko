// Package teahouse builds the example server, so that tests talk to a real one.
package teahouse

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

var build = sync.OnceValues(func() (string, error) {
	dir, err := os.MkdirTemp("", "teahouse")
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, "teahouse")
	if runtime.GOOS == "windows" {
		path += ".exe"
	}
	_, here, _, _ := runtime.Caller(0)
	cmd := exec.Command("go", "build", "-o", path, "./examples/teahouse") //nolint:noctx // it is short, and only for tests
	cmd.Dir = filepath.Join(filepath.Dir(here), "..", "..")
	cmd.Stderr = os.Stderr
	return path, cmd.Run()
})

// Path is the program. It is built once for each package that is tested.
func Path(t testing.TB) string {
	t.Helper()
	path, err := build()
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// Web starts one that speaks over HTTP, and gives its address.
func Web(t testing.TB) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), Path(t), "--http", "127.0.0.1:0")
	logs, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	line, err := bufio.NewReader(logs).ReadString('\n')
	_, address, ok := strings.Cut(strings.TrimSpace(line), "open at ")
	if !ok {
		t.Fatalf("the teahouse is not open: %q, %v", line, err)
	}
	return address
}
