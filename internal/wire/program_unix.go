//go:build !windows

package wire

import (
	"os/exec"
	"syscall"
)

// ownGroup keeps a server together with what it starts, as npx does, so that nothing stays behind.
func ownGroup(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

func interrupt(cmd *exec.Cmd) { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM) }

func kill(cmd *exec.Cmd) { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }

// sweep ends what a server left behind. The group has its number for as long as somebody is in it.
func sweep(cmd *exec.Cmd) { interrupt(cmd) }
