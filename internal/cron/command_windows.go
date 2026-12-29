package cron

import "os/exec"

// CommandContext already terminates the command on cancellation.
// Windows does not support Unix process groups.
func configureCommand(*exec.Cmd) {}
