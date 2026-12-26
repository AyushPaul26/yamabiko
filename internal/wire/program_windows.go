package wire

import (
	"context"
	"os/exec"
	"strconv"
)

func ownGroup(*exec.Cmd) {}

// sweep does nothing, because the number of a process that left can be of another one.
func sweep(*exec.Cmd) {}

// Windows has no signal to ask nicely, so there is only one way.
func interrupt(cmd *exec.Cmd) { kill(cmd) }

func kill(cmd *exec.Cmd) {
	if exec.CommandContext(context.Background(), "taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run() != nil {
		_ = cmd.Process.Kill()
	}
}
