package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
	_ "time/tzdata"

	"github.com/moov-io/base"
	"github.com/moov-io/base/log"
)

const usageText = `bankcron runs a command only on Federal Reserve banking days.

Usage:
  bankcron [--] command [args...]
  bankcron --help
  bankcron --version

Exit codes:
  0  the command succeeded, or today is not a banking day
  1  bankcron failed (no command, invalid TZ, or the command could not be started)
  N  the command exited with status N

The default timezone is UTC. Set TZ to an IANA timezone (for example
America/Chicago) to choose the location used to decide the banking day.

bankcron embeds the IANA timezone database. The moov/bankcron image also includes a shell, curl, and system tzdata.
`

type cliAction int

const (
	cliRun cliAction = iota
	cliHelp
	cliVersion
)

func parseCLI(args []string) (cliAction, []string) {
	if len(args) == 0 {
		return cliRun, args
	}
	switch args[0] {
	case "--help", "-h":
		return cliHelp, nil
	case "--version", "-version":
		return cliVersion, nil
	default:
		return cliRun, commandArgs(args)
	}
}

func main() {
	action, args := parseCLI(os.Args[1:])
	switch action {
	case cliHelp:
		fmt.Fprint(os.Stdout, usageText)
		os.Exit(0)
	case cliVersion:
		fmt.Println(currentVersion())
		os.Exit(0)
	case cliRun:
	}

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
		args:   args,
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

	cmd := exec.Command(name, args...)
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
