package ach

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestFinding22_MergeDirEmptyFSOverriddenByOSFilesystem(t *testing.T) {
	// Put a file directly in the temp working directory while passing an in-memory FS
	// whose "empty" directory has no files. MergeDir rewrites dir to "." after fs.Sub,
	// and walkDir falls back to os.ReadDir(".") whenever the FS directory is empty,
	// picking up unrelated files from the OS working directory.
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "host-leak.ach"), []byte("not-a-valid-ach-file\n"), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	t.Chdir(tmpDir)

	memFS := fstest.MapFS{
		"empty": &fstest.MapFile{Mode: fs.ModeDir | 0o755},
	}

	files, err := MergeDir("empty", Conditions{}, &MergeDirOptions{FS: memFS})
	if err != nil {
		t.Fatalf("MergeDir on empty in-memory FS returned error (fell back to OS filesystem): %v", err)
	}
	if len(files) != 0 {
		t.Errorf("MergeDir on empty in-memory FS returned %d files, want 0", len(files))
	}
}
