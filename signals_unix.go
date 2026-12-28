//go:build !windows

package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"unsafe"
)

func isTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	var pgrp int32
	// #nosec G103 -- ioctl TIOCGPGRP requires a pointer to an int32 pgrp output buffer
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), syscall.TIOCGPGRP, uintptr(unsafe.Pointer(&pgrp)))
	return errno == 0
}

func configureCmd(cmd *exec.Cmd) bool {
	if isTerminal(cmd.Stdin) {
		return false
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return true
}

func forwardedSignals(usePgid bool) []os.Signal {
	candidates := []os.Signal{syscall.SIGTERM}
	if usePgid {
		candidates = []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT}
	}
	var out []os.Signal
	for _, sig := range candidates {
		if !signal.Ignored(sig) {
			out = append(out, sig)
		}
	}
	return out
}

func forwardSignal(proc *os.Process, sig os.Signal, usePgid bool) error {
	if usePgid {
		if s, ok := sig.(syscall.Signal); ok {
			err := syscall.Kill(-proc.Pid, s)
			if errors.Is(err, syscall.ESRCH) {
				return os.ErrProcessDone
			}
			return err
		}
	}
	return proc.Signal(sig)
}

func signalExitCode(exitErr *exec.ExitError) (int, bool) {
	if ws, ok := exitErr.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		return 128 + int(ws.Signal()), true
	}
	return 0, false
}
