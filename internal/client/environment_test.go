package client

import (
	"slices"
	"strings"
	"testing"
)

func TestAServerOfAProjectDoesNotGetTheKeysOfTheShell(t *testing.T) {
	t.Setenv("SOME_CLOUD_KEY", "secret")
	env := environment(map[string]string{"TEA": "green"}, true)
	if slices.Contains(env, "SOME_CLOUD_KEY=secret") || !slices.Contains(env, "TEA=green") {
		t.Errorf("it gets %v", env)
	}
	if !slices.ContainsFunc(env, func(line string) bool { return strings.HasPrefix(strings.ToUpper(line), "PATH=") }) {
		t.Error("it does not get the PATH, and would not find its programs")
	}
	if !slices.Contains(environment(nil, false), "SOME_CLOUD_KEY=secret") {
		t.Error("a server from the command line runs as any other command, with everything")
	}
}
