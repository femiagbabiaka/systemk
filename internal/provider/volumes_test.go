package provider

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileMode(t *testing.T) {
	var tests = []struct {
		mode os.FileMode
	}{
		{0644},
		{0400},
		{0750},
	}

	dir := t.TempDir()
	for _, test := range tests {
		// Empty uid/gid parse to -1, making the chown a no-op so the test
		// runs unprivileged.
		if err := writeFile(dir, "file", "", "", []byte("data"), test.mode); err != nil {
			t.Fatal(err)
		}
		fi, err := os.Stat(filepath.Join(dir, "file"))
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != test.mode {
			t.Fatalf("expected mode %o, got %o", test.mode, fi.Mode().Perm())
		}
	}
}

func TestFileMode(t *testing.T) {
	if m := fileMode(nil, 0644); m != 0644 {
		t.Fatalf("expected default 0644, got %o", m)
	}
	mode := int32(0400)
	if m := fileMode(&mode, 0644); m != 0400 {
		t.Fatalf("expected 0400, got %o", m)
	}
}
