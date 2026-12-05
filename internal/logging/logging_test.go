package logging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readLog(t *testing.T, dir string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(dir, dirName, fileName))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	return string(data)
}

func TestLoggerWrites(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)

	logger := New(false)
	defer logger.Close()
	logger.Info("hello", "name", "world")
	logger.Debug("hidden unless debug")

	content := readLog(t, dir)
	if !strings.Contains(content, "hello") || !strings.Contains(content, "name=world") {
		t.Errorf("log does not contain the record: %q", content)
	}
	if strings.Contains(content, "hidden unless debug") {
		t.Error("debug record was written without debug mode")
	}
}

func TestDebugMode(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)

	logger := New(true)
	defer logger.Close()
	logger.Debug("debug line")

	if content := readLog(t, dir); !strings.Contains(content, "debug line") {
		t.Error("debug record was not written in debug mode")
	}
}

func TestRotation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)

	logger := New(false)
	payload := strings.Repeat("x", 1024)
	for i := 0; i < 1200; i++ {
		logger.Info(payload)
	}
	if err := logger.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	entries, err := os.ReadDir(filepath.Join(dir, dirName))
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) < 2 {
		t.Fatalf("expected a rotated file, found %d entries", len(entries))
	}
}
