package fileutil

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestZipReportsWriteErrorForSingleFile(t *testing.T) {
	if info, err := os.Stat("/dev/full"); err != nil || info.Mode()&os.ModeCharDevice == 0 {
		t.Skip("requires /dev/full")
	}

	// A small entry fits in the ZIP writer's buffer until Close.
	src := filepath.Join(t.TempDir(), "small.txt")
	if err := os.WriteFile(src, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Zip(src, "/dev/full"); !errors.Is(err, syscall.ENOSPC) {
		t.Fatalf("Zip returned %v, want ENOSPC", err)
	}
}
