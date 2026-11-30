package main

import (
	"testing"
	"time"

	"github.com/moov-io/base"
	"github.com/moov-io/base/log"

	"github.com/stretchr/testify/require"
)

func TestRunner(t *testing.T) {
	nyc, _ := time.LoadLocation("America/New_York")
	when := time.Date(2021, time.December, 2, 12, 0, 0, 0, nyc)
	rr := &runner{
		logger: log.NewNopLogger(),
		now:    base.NewTime(when),
		args:   []string{"date", "-u"},
	}
	output, err := rr.run()
	require.NoError(t, err)
	require.Contains(t, string(output), "UTC")
}

func TestRunner__Holiday(t *testing.T) {
	nyc, _ := time.LoadLocation("America/New_York")
	when := time.Date(2021, time.July, 4, 12, 0, 0, 0, nyc)
	rr := &runner{
		logger: log.NewNopLogger(),
		now:    base.NewTime(when),
		args:   []string{"date", "-u"},
	}
	output, err := rr.run()
	require.NoError(t, err)
	require.Empty(t, output)
}

func TestRunner__Error(t *testing.T) {
	nyc, _ := time.LoadLocation("America/New_York")
	when := time.Date(2021, time.December, 2, 12, 0, 0, 0, nyc)
	rr := &runner{
		logger: log.NewNopLogger(),
		now:    base.NewTime(when),
		args:   []string{"date", "-invalid"},
	}
	output, err := rr.run()
	require.Error(t, err)
	require.Empty(t, output)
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
	nyc, _ := time.LoadLocation("America/New_York")
	when := time.Date(2021, time.December, 2, 12, 0, 0, 0, nyc)
	rr := &runner{
		logger: log.NewNopLogger(),
		now:    base.NewTime(when),
		args:   commandArgs([]string{"--", "date", "-u"}),
	}
	output, err := rr.run()
	require.NoError(t, err)
	require.Contains(t, string(output), "UTC")
}

func TestRunner_BareDashes(t *testing.T) {
	nyc, _ := time.LoadLocation("America/New_York")
	when := time.Date(2021, time.December, 2, 12, 0, 0, 0, nyc)
	rr := &runner{
		logger: log.NewNopLogger(),
		now:    base.NewTime(when),
		args:   commandArgs([]string{"--"}),
	}
	output, err := rr.run()
	require.Error(t, err)
	require.Empty(t, output)
}
