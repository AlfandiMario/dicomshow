package dump

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestFindDCMDumpMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := FindDCMDump()
	if err == nil {
		t.Fatal("expected error when dcmdump is missing")
	}
}

func TestRunFailureCapturesStderr(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script test")
	}

	dir := t.TempDir()
	bin := filepath.Join(dir, "dcmdump")
	script := "#!/bin/sh\necho boom 1>&2\nexit 2\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatalf("write script: %v", err)
	}

	res, err := Run(bin, "fake.dcm")
	if err == nil {
		t.Fatal("expected run error")
	}
	if !strings.Contains(res.Stderr, "boom") {
		t.Fatalf("expected stderr to contain boom, got %q", res.Stderr)
	}
}

func TestValidateFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "x.dcm")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ValidateFile(file); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
