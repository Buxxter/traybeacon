// Package autostart manages the HKCU Run entry used to start the application
// at user logon.
package autostart

import (
	"errors"
	"fmt"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

const (
	valueName = "traybeacon"
	runKey    = `Software\Microsoft\Windows\CurrentVersion\Run`
)

// Install writes the Run entry with a quoted absolute executable path.
func Install(executable string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("open Run key: %w", err)
	}
	defer key.Close()

	if err := key.SetStringValue(valueName, fmt.Sprintf("%q", executable)); err != nil {
		return fmt.Errorf("write Run value: %w", err)
	}
	return nil
}

// Remove deletes the Run entry. Missing entries are not an error.
func Remove() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
			return nil
		}
		return fmt.Errorf("open Run key: %w", err)
	}
	defer key.Close()

	if err := key.DeleteValue(valueName); err != nil && !errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
		return fmt.Errorf("delete Run value: %w", err)
	}
	return nil
}

// Enabled reports whether the Run entry is present.
func Enabled() (bool, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
			return false, nil
		}
		return false, fmt.Errorf("open Run key: %w", err)
	}
	defer key.Close()

	if _, _, err := key.GetStringValue(valueName); err != nil {
		if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
			return false, nil
		}
		return false, fmt.Errorf("read Run value: %w", err)
	}
	return true, nil
}
