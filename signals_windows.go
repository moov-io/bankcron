//go:build windows

package main

import (
	"os"
	"os/exec"
)

func configureCmd(_ *exec.Cmd) bool {
	return false
}

func forwardedSignals(_ bool) []os.Signal {
	return nil
}

func forwardSignal(proc *os.Process, sig os.Signal, _ bool) error {
	return proc.Signal(sig)
}

func signalExitCode(_ *exec.ExitError) (int, bool) {
	return 0, false
}
