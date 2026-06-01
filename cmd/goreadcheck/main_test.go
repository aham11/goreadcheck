package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIValidInput(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ok.txt")

	if err := os.WriteFile(path, []byte("hello\n"), 0644); err != nil {
		fatal(t, "write test file: %v", err)
	}

	cmd := exec.Command("go", "run", ".", path)

	output, err := cmd.CombinedOutput()
	if err != nil {
		fatal(t, "run CLI: %v\noutput: %s", err, output)
	}

	if !strings.Contains(string(output), "input valid") {
		fatal(t, "output = %q, want input valid", output)
	}
}

func fatal(t *testing.T, format string, args ...any) {
	t.Helper()
	t.Fatalf(format, args...)
}
