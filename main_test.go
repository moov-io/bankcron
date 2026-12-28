package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/moov-io/base"
	"github.com/moov-io/base/log"

	"github.com/stretchr/testify/require"
)

func bankingThursday() base.Time {
	nyc, _ := time.LoadLocation("America/New_York")
	when := time.Date(2021, time.December, 2, 12, 0, 0, 0, nyc)
	return base.NewTime(when)
}

func independenceDay2021() base.Time {
	nyc, _ := time.LoadLocation("America/New_York")
	when := time.Date(2021, time.July, 4, 12, 0, 0, 0, nyc)
	return base.NewTime(when)
}

func TestRunner(t *testing.T) {
	var stdout, stderr bytes.Buffer
	rr := &runner{
		logger: log.NewNopLogger(),
		now:    bankingThursday(),
		args:   []string{"date", "-u"},
		stdout: &stdout,
		stderr: &stderr,
	}
	code := rr.run()
	require.Equal(t, 0, code)
	require.Contains(t, stdout.String(), "UTC")
	require.Empty(t, stderr.String())
}

func TestRunner__Holiday(t *testing.T) {
	var stdout bytes.Buffer
	rr := &runner{
		logger: log.NewNopLogger(),
		now:    independenceDay2021(),
		args:   []string{"date", "-u"},
		stdout: &stdout,
	}
	code := rr.run()
	require.Equal(t, 0, code)
	require.Empty(t, stdout.String())
}

func TestRunner__Error(t *testing.T) {
	var stdout, stderr bytes.Buffer
	rr := &runner{
		logger: log.NewNopLogger(),
		now:    bankingThursday(),
		args:   []string{"date", "-invalid"},
		stdout: &stdout,
		stderr: &stderr,
	}
	code := rr.run()
	require.NotEqual(t, 0, code)
}

func TestCommandArgs(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{
			name: "strips a leading --",
			in:   []string{"--", "curl", "-v", "-L", "https://moov.io"},
			want: []string{"curl", "-v", "-L", "https://moov.io"},
		},
		{
			name: "leaves a command without -- unchanged",
			in:   []string{"echo", "hi"},
			want: []string{"echo", "hi"},
		},
		{
			name: "strips only the first --",
			in:   []string{"--", "--", "echo", "hi"},
			want: []string{"--", "echo", "hi"},
		},
		{
			name: "bare -- leaves no command",
			in:   []string{"--"},
			want: []string{},
		},
		{
			name: "empty args",
			in:   nil,
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, commandArgs(tt.in))
		})
	}
}

func TestRunner_LeadingDashes(t *testing.T) {
	var stdout bytes.Buffer
	rr := &runner{
		logger: log.NewNopLogger(),
		now:    bankingThursday(),
		args:   commandArgs([]string{"--", "date", "-u"}),
		stdout: &stdout,
	}
	code := rr.run()
	require.Equal(t, 0, code)
	require.Contains(t, stdout.String(), "UTC")
}

func TestRunner_BareDashes(t *testing.T) {
	rr := &runner{
		logger: log.NewNopLogger(),
		now:    bankingThursday(),
		args:   commandArgs([]string{"--"}),
	}
	code := rr.run()
	require.Equal(t, 1, code)
}

func TestRunner_NoCommand(t *testing.T) {
	rr := &runner{
		logger: log.NewNopLogger(),
		now:    bankingThursday(),
	}
	code := rr.run()
	require.Equal(t, 1, code)
}

func TestRunner_ChildStdioAndExitCode(t *testing.T) {
	var stdout, stderr bytes.Buffer
	rr := &runner{
		logger: log.NewNopLogger(),
		now:    bankingThursday(),
		args:   helperArgs("child-stdout", "child-stderr", 3),
		env:    []string{"GO_WANT_HELPER_PROCESS=1"},
		stdin:  strings.NewReader("child-stdin\n"),
		stdout: &stdout,
		stderr: &stderr,
	}
	code := rr.run()
	require.Equal(t, 3, code)
	require.Contains(t, stdout.String(), "child-stdin")
	require.Contains(t, stdout.String(), "child-stdout")
	require.Contains(t, stderr.String(), "child-stderr")
}

func TestRunner_ChildSuccessStreamsOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	rr := &runner{
		logger: log.NewNopLogger(),
		now:    bankingThursday(),
		args:   helperArgs("ok-stdout", "ok-stderr", 0),
		env:    []string{"GO_WANT_HELPER_PROCESS=1"},
		stdout: &stdout,
		stderr: &stderr,
	}
	code := rr.run()
	require.Equal(t, 0, code)
	require.Contains(t, stdout.String(), "ok-stdout")
	require.Contains(t, stderr.String(), "ok-stderr")
}

func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}

	args := os.Args
	idx := -1
	for i, a := range args {
		if a == "--" {
			idx = i + 1
			break
		}
	}
	if idx < 0 || len(args[idx:]) < 3 {
		os.Exit(2)
	}
	rest := args[idx:]

	in, _ := io.ReadAll(os.Stdin)
	_, _ = os.Stdout.Write(in)
	_, _ = os.Stdout.WriteString(rest[0] + "\n")
	_, _ = os.Stderr.WriteString(rest[1] + "\n")
	code, err := strconv.Atoi(rest[2])
	if err != nil {
		os.Exit(2)
	}
	os.Exit(code)
}

func helperArgs(stdout, stderr string, exit int) []string {
	return []string{os.Args[0], "-test.run=TestHelperProcess", "--", stdout, stderr, strconv.Itoa(exit)}
}

func TestParseCLI(t *testing.T) {
	tests := []struct {
		name       string
		in         []string
		wantAction cliAction
		wantArgs   []string
	}{
		{name: "no args", in: nil, wantAction: cliRun, wantArgs: nil},
		{name: "--help", in: []string{"--help"}, wantAction: cliHelp, wantArgs: nil},
		{name: "-h", in: []string{"-h"}, wantAction: cliHelp, wantArgs: nil},
		{name: "--version", in: []string{"--version"}, wantAction: cliVersion, wantArgs: nil},
		{name: "-version", in: []string{"-version"}, wantAction: cliVersion, wantArgs: nil},
		{name: "command", in: []string{"curl", "-L", "https://moov.io"}, wantAction: cliRun, wantArgs: []string{"curl", "-L", "https://moov.io"}},
		{name: "strips -- then runs", in: []string{"--", "curl", "-L", "https://moov.io"}, wantAction: cliRun, wantArgs: []string{"curl", "-L", "https://moov.io"}},
		{name: "-- --help is a command", in: []string{"--", "--help"}, wantAction: cliRun, wantArgs: []string{"--help"}},
		{name: "--help before command is help", in: []string{"--help", "curl"}, wantAction: cliHelp, wantArgs: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			action, args := parseCLI(tt.in)
			require.Equal(t, tt.wantAction, action)
			require.Equal(t, tt.wantArgs, args)
		})
	}
}

func TestHelpAndVersionFlags(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "bankcron-flags-test")
	cmd := exec.Command("go", "build", "-ldflags", "-X main.Version=v9.9.9-flags", "-o", bin, ".")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))

	t.Run("version", func(t *testing.T) {
		run := exec.Command(bin, "--version")
		run.Env = append(os.Environ(), "TZ=Bad/Zone")
		got, err := run.CombinedOutput()
		require.NoError(t, err)
		require.Equal(t, "v9.9.9-flags\n", string(got))
	})

	t.Run("help", func(t *testing.T) {
		run := exec.Command(bin, "--help")
		got, err := run.CombinedOutput()
		require.NoError(t, err)
		require.Contains(t, string(got), "Usage:")
		require.Contains(t, string(got), "bankcron --version")
		require.NotContains(t, string(got), "starting bankcron")
	})
}

func TestEmbeddedTZData(t *testing.T) {
	cmd := exec.Command("go", "list", "-deps", ".")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	require.Contains(t, strings.Fields(string(out)), "time/tzdata")
}
