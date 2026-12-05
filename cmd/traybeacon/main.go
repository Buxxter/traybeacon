// Command traybeacon keeps Windows notification-area icons in sync with
// a schedule described in config.yaml next to the executable.
//
// The process runs without a console window. It is built with
// -H=windowsgui; see scripts/build.ps1.
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/buxxter/traybeacon/internal/app"
	"github.com/buxxter/traybeacon/internal/autostart"
	"github.com/buxxter/traybeacon/internal/config"
	"github.com/buxxter/traybeacon/internal/logging"
	"github.com/buxxter/traybeacon/internal/tray"
	"github.com/buxxter/traybeacon/internal/win32"
)

const (
	configName          = "config.yaml"
	singleInstanceMutex = `Local\traybeacon-singleton`
	repositoryURL       = "https://github.com/buxxter/traybeacon"
	appUserModelID      = "Buxxter.TrayBeacon"
)

// version is injected at build time:
//
//	go build -ldflags "-X main.version=1.2.3"
var version = "dev"

func main() {
	var (
		showVersion = flag.Bool("version", false, "print version and exit")
		debug       = flag.Bool("debug", false, "enable debug logging")
		autostart   = flag.String("autostart", "", "manage autostart: install|remove")
	)
	flag.Parse()

	if *showVersion {
		fmt.Fprintln(os.Stderr, version)
		return
	}

	if *autostart != "" {
		handleAutostart(*autostart)
		return
	}

	logger := logging.New(*debug)
	defer logger.Close()
	slog.SetDefault(logger.Logger)

	mainLog := logger.With("component", "main")
	mainLog.Info("starting", "version", version)
	if err := run(logger.Logger); err != nil {
		mainLog.Error("fatal", "error", err)
		os.Exit(1)
	}
	mainLog.Info("stopped")
}

func run(logger *slog.Logger) error {
	log := logger.With("component", "main")

	if err := win32.SetAppUserModelID(appUserModelID); err != nil {
		log.Warn("set app user model id", "error", err)
	}

	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate executable: %w", err)
	}
	configPath := filepath.Join(filepath.Dir(executable), configName)

	if _, err := config.EnsureFile(configPath); err != nil {
		return fmt.Errorf("create config: %w", err)
	}

	mutex, alreadyRunning, err := win32.CreateMutex(singleInstanceMutex)
	if err != nil {
		return fmt.Errorf("create mutex: %w", err)
	}
	defer win32.CloseHandle(mutex)

	if alreadyRunning {
		// The first instance may still be creating its window: retry briefly.
		for attempt := 0; attempt < 20; attempt++ {
			if tray.SignalReload() {
				log.Info("another instance is running", "action", "reload signalled")
				return nil
			}
			time.Sleep(100 * time.Millisecond)
		}
		log.Info("another instance is running", "action", "window not found")
		return nil
	}

	log.Info("config", "path", configPath)
	return app.Run(app.Options{
		ConfigPath: configPath,
		Logger:     logger,
		Version:    version,
		Repository: repositoryURL,
		LogPath:    logging.Path(),
	})
}

func handleAutostart(action string) {
	executable, err := os.Executable()
	if err != nil {
		os.Exit(1)
	}

	switch action {
	case "install":
		if err := autostart.Install(executable); err != nil {
			os.Exit(1)
		}
	case "remove":
		if err := autostart.Remove(); err != nil {
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "invalid -autostart value %q (want install or remove)\n", action)
		os.Exit(2)
	}
}
