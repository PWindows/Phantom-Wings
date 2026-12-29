//go:build unix

package cron

import (
	"os/exec"
	"syscall"
)

func configureCommand(cmd *exec.Cmd) {
	// The command gets its own process group, so that a timeout also stops the processes
	// it started. They would otherwise still be running when the command is retried.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
}
