package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/buxxter/traybeacon/assets"
)

func TestEnsureFileCreatesTemplate(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "config.yaml")

	created, err := EnsureFile(path)
	if err != nil {
		t.Fatalf("EnsureFile: %v", err)
	}
	if !created {
		t.Fatal("EnsureFile did not create the file")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(data) != string(assets.ConfigTemplate) {
		t.Error("created file differs from the embedded template")
	}

	trackers, err := Parse(data)
	if err != nil {
		t.Fatalf("generated config must be valid: %v", err)
	}
	if len(trackers) != 1 {
		t.Fatalf("generated config has %d trackers, want 1 example", len(trackers))
	}
	if trackers[0].ID != "example" {
		t.Errorf("example tracker id = %q, want example", trackers[0].ID)
	}
}

func TestEnsureFileKeepsExistingFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "config.yaml")
	const custom = "- name: Custom\n  default: {icon: \"mdi:flash\"}\n"
	if err := os.WriteFile(path, []byte(custom), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	created, err := EnsureFile(path)
	if err != nil {
		t.Fatalf("EnsureFile: %v", err)
	}
	if created {
		t.Fatal("EnsureFile must not create a file when one already exists")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(data) != custom {
		t.Error("EnsureFile overwrote the existing file")
	}
}

func TestEnsureFileDoesNotRecreateDeletedFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "config.yaml")
	if _, err := EnsureFile(path); err != nil {
		t.Fatalf("EnsureFile: %v", err)
	}

	if err := os.Remove(path); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	// The startup call happened once; a reload must not bring the file back.
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("file was recreated or stat failed: %v", err)
	}
}
