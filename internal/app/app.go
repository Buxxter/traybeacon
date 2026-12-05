// Package app wires the configuration, the icon set and the tray together:
// it evaluates the schedule every 15 seconds and hot-reloads config.yaml.
package app

import (
	"crypto/sha256"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/buxxter/traybeacon/internal/autostart"
	"github.com/buxxter/traybeacon/internal/config"
	"github.com/buxxter/traybeacon/internal/icons"
	"github.com/buxxter/traybeacon/internal/tray"
	"github.com/buxxter/traybeacon/internal/win32"
)

const (
	// PollInterval is how often config.yaml and the schedule are re-evaluated.
	PollInterval = 15 * time.Second
	// RevealDuration is how long "Show ..." keeps an icon visible.
	RevealDuration = 20 * time.Second
)

type manager struct {
	configPath string
	iconSet    *icons.Set
	controller *tray.App
	logger     *slog.Logger

	mu          sync.Mutex
	hash        [sha256.Size]byte
	hasHash     bool
	trackers    []config.Tracker
	degraded    bool
	revealUntil map[string]time.Time
	last        map[string]string
}

// Options configures the application.
type Options struct {
	ConfigPath string
	Logger     *slog.Logger
	Version    string
	Repository string
	LogPath    string
}

// Run starts the application and blocks until the user chooses Exit.
func Run(opts Options) error {
	manager := &manager{
		configPath:  opts.ConfigPath,
		iconSet:     icons.New(),
		logger:      opts.Logger.With("component", "app"),
		revealUntil: make(map[string]time.Time),
		last:        make(map[string]string),
	}
	manager.controller = tray.New(tray.Options{
		ConfigPath:       opts.ConfigPath,
		OnReload:         manager.forceReload,
		OnReveal:         manager.reveal,
		Logger:           opts.Logger,
		AutostartEnabled: manager.autostartEnabled,
		OnAutostart:      manager.setAutostart,
		Version:          opts.Version,
		Repository:       opts.Repository,
		LogPath:          opts.LogPath,
	})

	manager.reloadAndPublish()
	done := make(chan struct{})
	go manager.watch(done)
	defer close(done)

	err := manager.controller.Run()
	manager.iconSet.Close()
	return err
}

func (m *manager) forceReload() {
	m.mu.Lock()
	m.hasHash = false
	m.mu.Unlock()
	m.reloadAndPublish()
}

func (m *manager) reveal(id string) {
	m.mu.Lock()
	m.revealUntil[id] = time.Now().Add(RevealDuration)
	m.mu.Unlock()

	logging := m.logger
	logging.Info("reveal", "id", id, "duration", RevealDuration)
	m.reloadAndPublish()
	time.AfterFunc(RevealDuration, m.reloadAndPublish)
}

func (m *manager) autostartEnabled() bool {
	enabled, err := autostart.Enabled()
	if err != nil {
		m.logger.Error("read autostart", "error", err)
		return false
	}
	return enabled
}

func (m *manager) setAutostart(enable bool) {
	executable, err := os.Executable()
	if err != nil {
		m.logger.Error("change autostart", "enable", enable, "error", err)
		return
	}

	if enable {
		err = autostart.Install(executable)
	} else {
		err = autostart.Remove()
	}
	if err != nil {
		m.logger.Error("change autostart", "enable", enable, "error", err)
		return
	}
	m.logger.Info("autostart changed", "enabled", enable)
}

func (m *manager) watch(done <-chan struct{}) {
	ticker := time.NewTicker(PollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			m.reloadAndPublish()
		case <-done:
			return
		}
	}
}

func (m *manager) reloadAndPublish() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.reloadLocked()
	icons, statuses := m.iconsLocked(time.Now())
	m.controller.SetState(icons, statuses)
}

func (m *manager) reloadLocked() {
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		m.logger.Error("read config", "error", err)
		m.degraded = true
		return
	}

	sum := sha256.Sum256(data)
	if m.hasHash && sum == m.hash {
		return
	}
	m.hash = sum
	m.hasHash = true

	trackers, err := config.Parse(data)
	if err != nil {
		// Keep the last good configuration and mark the state as degraded.
		m.logger.Error("parse config", "error", err)
		m.degraded = true
		return
	}
	m.trackers = trackers
	m.degraded = false
	m.logger.Info("config loaded", "trackers", len(trackers))
}

func (m *manager) iconsLocked(now time.Time) ([]tray.Icon, []tray.Status) {
	now = now.Truncate(time.Minute)

	if len(m.trackers) == 0 {
		label := "no trackers"
		if m.degraded {
			label = "config error"
		}
		return []tray.Icon{serviceIcon(label)}, nil
	}

	icons := make([]tray.Icon, 0, len(m.trackers))
	statuses := make([]tray.Status, 0, len(m.trackers))

	for _, tracker := range m.trackers {
		state := tracker.StateAt(now)

		visible := state.Visible
		if !visible {
			if until, ok := m.revealUntil[tracker.ID]; ok && time.Now().Before(until) {
				visible = true
			}
		}

		label := state.Label
		if m.degraded {
			label += " [!]"
		}

		signature := fmt.Sprintf("%s|%s|%s|%t", state.Icon, state.Color, label, visible)
		if previous, ok := m.last[tracker.ID]; !ok || previous != signature {
			m.logger.Info("tracker state",
				"id", tracker.ID,
				"icon", state.Icon,
				"color", state.Color,
				"label", label,
				"visible", visible,
			)
			m.last[tracker.ID] = signature
		}

		statuses = append(statuses, tray.Status{
			ID:      tracker.ID,
			Label:   label,
			Visible: visible,
		})
		if !visible {
			continue
		}

		hicon, err := m.iconSet.HICON(state.Icon, state.Color)
		if err != nil {
			hicon = appIcon()
		}
		icons = append(icons, tray.Icon{
			Name:    tracker.ID,
			Tooltip: label,
			HIcon:   hicon,
		})
	}

	if len(icons) == 0 {
		icons = append(icons, serviceIcon("all hidden"))
	}
	return icons, statuses
}

func serviceIcon(tooltip string) tray.Icon {
	return tray.Icon{Name: tooltip, Tooltip: tooltip, HIcon: appIcon()}
}

// appIcon returns the application icon embedded in the executable, with the
// stock information icon as a fallback (for builds without resources).
func appIcon() win32.HICON {
	if instance, err := win32.GetModuleHandle(); err == nil {
		if hicon, err := win32.LoadIconResource(instance, "APP"); err == nil {
			return hicon
		}
	}
	return infoIcon()
}

func infoIcon() win32.HICON {
	hicon, err := win32.LoadIcon(0, uintptr(win32.IDI_INFORMATION))
	if err != nil {
		return 0
	}
	return hicon
}
