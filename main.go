package main

import (
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/moov-io/base"
	"github.com/moov-io/base/log"
)

func main() {
	logger := log.NewDefaultLogger()

	location := time.UTC
	if ll := os.Getenv("TZ"); ll != "" {
		if loc, err := time.LoadLocation(ll); err != nil {
			logger.Error().LogErrorf("unable to load location: %w", err)
			os.Exit(1)
		} else {
			location = loc
		}
	}

	logger = logger.Info().With(log.Fields{
		"location": log.String(location.String()),
	})
	logger.Logf("starting bankcron %s", currentVersion())

	rr := &runner{
		logger: logger,
		now:    base.Now(location),
		args:   commandArgs(os.Args[1:]),
	}
	os.Exit(rr.run())
}

// commandArgs returns the wrapped command and its arguments.
// A leading "--" is removed so Docker-style invocations work
// (for example, "docker run moov/bankcron -- curl ...").
func commandArgs(args []string) []string {
	if len(args) > 0 && args[0] == "--" {
		return args[1:]
	}
	return args
}

type runner struct {
	logger log.Logger
	now    base.Time
	args   []string
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
	env    []string
}

func (r *runner) run() int {
	if !r.now.IsBankingDay() {
		r.logger.Info().Log("skipping since it's not a banking day")
		return 0
	}

	if len(r.args) < 1 {
		r.logger.Error().LogErrorf("no command specified")
		return 1
	}

	name := r.args[0]
	var args []string
	if len(r.args) > 1 {
		args = r.args[1:]
	}

	r.logger.Info().Logf("running %s", name)

	cmd := exec.Command(name, args...) //nolint:gosec
	if r.stdin != nil {
		cmd.Stdin = r.stdin
	} else {
		cmd.Stdin = os.Stdin
	}
	if r.stdout != nil {
		cmd.Stdout = r.stdout
	} else {
		cmd.Stdout = os.Stdout
	}
	if r.stderr != nil {
		cmd.Stderr = r.stderr
	} else {
		cmd.Stderr = os.Stderr
	}
	if r.env != nil {
		cmd.Env = append(os.Environ(), r.env...)
	}

	err := cmd.Run()
	if err != nil {
		r.logger.Error().LogErrorf("problem running %s: %v", name, err)
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode()
		}
		return 1
	}
	return 0
}
