package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCurrentVersion_UsesLinkedVersion(t *testing.T) {
	old := Version
	t.Cleanup(func() { Version = old })

	Version = "v9.9.9-test"
	require.Equal(t, "v9.9.9-test", currentVersion())
}

func TestCurrentVersion_BuildInfoOrDevel(t *testing.T) {
	old := Version
	t.Cleanup(func() { Version = old })

	Version = ""
	got := currentVersion()
	require.NotEmpty(t, got)
}

func TestVersionLdflags(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "bankcron-version-test")
	cmd := exec.Command("go", "build", "-ldflags", "-X main.Version=v1.2.3-ldflag", "-o", bin, ".")
	cmd.Dir = "."
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))

	// The binary logs the version on startup, then exits 1 when no command is given.
	run := exec.Command(bin)
	run.Env = append(os.Environ(), "TZ=UTC")
	got, _ := run.CombinedOutput()
	require.Contains(t, string(got), "starting bankcron v1.2.3-ldflag")
}
