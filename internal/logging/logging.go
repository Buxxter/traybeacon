// Package logging configures structured logging to a rotating file using
// log/slog and lumberjack.
package logging

import (
	"log/slog"
	"os"
	"path/filepath"

	"gopkg.in/natefinch/lumberjack.v2"
)

const (
	maxSizeMB  = 1
	maxBackups = 1
	fileName   = "app.log"
	dirName    = "traybeacon"
)

// Logger is a slog logger with a rotating file behind it.
type Logger struct {
	*slog.Logger
	file *lumberjack.Logger
}

// New builds a logger that writes to app.log. The file is rotated when it
// reaches maxSizeMB; one backup is kept. In debug mode debug records are
// written as well.
func New(debug bool) *Logger {
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}

	file := &lumberjack.Logger{
		Filename:   logPath(),
		MaxSize:    maxSizeMB,
		MaxBackups: maxBackups,
		LocalTime:  true,
	}
	handler := slog.NewTextHandler(file, &slog.HandlerOptions{Level: level})
	return &Logger{Logger: slog.New(handler), file: file}
}

// Close closes the log file.
func (l *Logger) Close() error {
	if l == nil || l.file == nil {
		return nil
	}
	return l.file.Close()
}

// Path returns the resolved log file path.
func Path() string {
	return logPath()
}

func logPath() string {
	if dir := os.Getenv("LOCALAPPDATA"); dir != "" {
		full := filepath.Join(dir, dirName)
		if err := os.MkdirAll(full, 0o755); err == nil {
			return filepath.Join(full, fileName)
		}
	}

	executable, err := os.Executable()
	if err != nil {
		return fileName
	}
	return filepath.Join(filepath.Dir(executable), "traybeacon.log")
}
