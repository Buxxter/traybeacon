package config

import (
	"errors"
	"io/fs"
	"os"

	"github.com/buxxter/traybeacon/assets"
)

// EnsureFile creates path from the embedded template when the file does not
// exist yet. It never overwrites an existing file and reports whether a file
// was created.
//
// The function is meant to be called once at startup, not on every reload:
// a file deleted while the program is running must stay deleted.
func EnsureFile(path string) (bool, error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return false, nil
		}
		return false, err
	}

	if _, err := file.Write(assets.ConfigTemplate); err != nil {
		file.Close()
		// Do not leave a half-written file behind.
		os.Remove(path)
		return false, err
	}
	if err := file.Close(); err != nil {
		os.Remove(path)
		return false, err
	}
	return true, nil
}
