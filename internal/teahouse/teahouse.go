// Package teahouse builds the example server, so that tests talk to a real one.
package teahouse

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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
