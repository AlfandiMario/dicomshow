package dump

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Result struct {
	Stdout string
	Stderr string
}

func ValidateFile(path string) error {
	if path == "" {
		return errors.New("missing dicom file path")
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("cannot access file %q: %w", path, err)
	}
	if info.IsDir() {
		return fmt.Errorf("path %q is a directory, expected a DICOM file", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("file %q is not readable: %w", path, err)
	}
	_ = f.Close()
	return nil
}

func FindDCMDump() (string, error) {
	local := filepath.Clean("dcmtk/dcmdump")
	if info, err := os.Stat(local); err == nil && !info.IsDir() {
		return local, nil
	}

	pathBin, err := exec.LookPath("dcmdump")
	if err == nil {
		return pathBin, nil
	}
	return "", errors.New("dcmdump binary not found. expected ./dcmtk/dcmdump or dcmdump in PATH")
}

func Run(binPath, dicomPath string) (Result, error) {
	cmd := exec.Command(binPath, dicomPath)
	out, err := cmd.Output()
	if err == nil {
		return Result{Stdout: string(out)}, nil
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return Result{
			Stdout: string(out),
			Stderr: strings.TrimSpace(string(exitErr.Stderr)),
		}, fmt.Errorf("dcmdump failed for %q: %w", dicomPath, err)
	}
	return Result{}, fmt.Errorf("failed to execute dcmdump: %w", err)
}
