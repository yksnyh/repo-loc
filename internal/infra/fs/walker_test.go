package fs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListFiles_WithSingleFileRoot(t *testing.T) {
	tmp := t.TempDir()
	filePath := filepath.Join(tmp, "sample.go")
	if err := os.WriteFile(filePath, []byte("package main\n"), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	files, err := NewWalker().ListFiles(filePath)
	if err != nil {
		t.Fatalf("ListFiles returned error: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("len(files)=%d want 1", len(files))
	}
	if files[0].RelPath != "sample.go" {
		t.Fatalf("RelPath=%q want sample.go", files[0].RelPath)
	}
	if files[0].AbsPath != filePath {
		t.Fatalf("AbsPath=%q want %q", files[0].AbsPath, filePath)
	}
}

func TestListFiles_WithSingleBinaryFileRoot(t *testing.T) {
	tmp := t.TempDir()
	filePath := filepath.Join(tmp, "sample.bin")
	if err := os.WriteFile(filePath, []byte{0x00, 0x01, 0x02}, 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	files, err := NewWalker().ListFiles(filePath)
	if err != nil {
		t.Fatalf("ListFiles returned error: %v", err)
	}
	if len(files) != 0 {
		t.Fatalf("len(files)=%d want 0", len(files))
	}
}
