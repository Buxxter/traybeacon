// Package tray owns the hidden window, the notification area icons and the
// context menu.
package tray

import (
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"github.com/buxxter/traybeacon/internal/win32"
)

const (
	callbackMessage   = win32.WM_APP + 1
	stateMessage      = win32.WM_APP + 2
	reloadMessage     = win32.WM_APP + 3
	commandExit       = 1
	commandReload     = 2
	commandOpenFile   = 3
	commandAutostart  = 4
	commandAbout      = 5
	commandOpenRepo   = 6
	commandCopyRepo   = 7
	revealCommandBase = 100

	// WindowClass is the class name of the hidden top-level window.
	WindowClass = "traybeacon-window"
	windowTitle = "traybeacon"

	errorClassExists = 1410
)

// Icon describes one notification area icon.
type Icon struct {
	Name    string
	Tooltip string
	HIcon   win32.HICON
}

// Status describes a configured tracker for the context menu: visible ones
// are shown as disabled entries, hidden ones can be revealed temporarily.
type Status struct {
	ID      string
	Label   string
	Visible bool
}

// Options configures the tray application.
type Options struct {
	// ConfigPath is opened by the "Open config.yaml" menu item.
	ConfigPath string
	// OnReload is called on the UI thread when the user asks to reload.
	OnReload func()
	// OnReveal is called on the UI thread to show a hidden tracker for a while.
	OnReveal func(id string)
	// Logger records tray events; it may be nil.
	Logger *slog.Logger
	// AutostartEnabled reports whether the Run entry currently exists.
	AutostartEnabled func() bool
	// OnAutostart enables or disables autostart.
	OnAutostart func(enable bool)
	// Version is shown in the About dialog.
	Version string
	// Repository is the project URL shown in the About dialog.
	Repository string
	// LogPath is the log file path shown in the About dialog.
	LogPath string
}

// App is a running tray application. The icon set can be replaced at any
// time with SetIcons.
type App struct {
	options Options

	mu       sync.Mutex
	icons    []Icon
	statuses []Status
	hwnd     win32.HWND
	nids     map[string]*win32.NOTIFYICONDATA
	next     uint32

	taskbarCreated uint32
	callback       uintptr
	logger         *slog.Logger
}

// New creates a tray application. Call Run to start it.
func New(options Options) *App {
	app := &App{
		options: options,
		nids:    make(map[string]*win32.NOTIFYICONDATA),
	}
	if options.Logger != nil {
		app.logger = options.Logger.With("component", "tray")
	}
	return app
}

// SetState replaces the desired icon set and the menu statuses. It is safe
// to call from any goroutine; the actual shell calls happen on the UI thread.
func (a *App) SetState(icons []Icon, statuses []Status) {
	a.mu.Lock()
	a.icons = icons
	a.statuses = statuses
	hwnd := a.hwnd
	a.mu.Unlock()

	if hwnd != 0 {
		_ = win32.PostMessage(hwnd, stateMessage, 0, 0)
	}
}

// Run creates the hidden window and runs the Windows message loop until the
// user chooses Exit. It locks the current OS thread, so call it from the
// main goroutine.
func (a *App) Run() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	return a.run()
}

func (a *App) run() error {
	instance, err := win32.GetModuleHandle()
	if err != nil {
		return fmt.Errorf("get module handle: %w", err)
	}

	a.callback = syscall.NewCallback(a.wndProc)

	classPtr, err := win32.UTF16Ptr(WindowClass)
	if err != nil {
		return err
	}

	icon := appIcon(instance)
	class := win32.WNDCLASSEX{
		CbSize:        uint32(unsafe.Sizeof(win32.WNDCLASSEX{})),
		LpfnWndProc:   a.callback,
		HInstance:     instance,
		HIcon:         icon,
		HIconSm:       icon,
		LpszClassName: classPtr,
	}
	if _, err := win32.RegisterClassEx(&class); err != nil {
		var errno syscall.Errno
		if !errors.As(err, &errno) || errno != errorClassExists {
			return fmt.Errorf("register window class: %w", err)
		}
	}

	hwnd, err := win32.CreateWindowEx(WindowClass, windowTitle, 0, instance)
	if err != nil {
		return fmt.Errorf("create window: %w", err)
	}

	a.mu.Lock()
	a.hwnd = hwnd
	a.mu.Unlock()

	if icon != 0 {
		win32.SendMessage(hwnd, win32.WM_SETICON, win32.ICON_BIG, uintptr(icon))
		win32.SendMessage(hwnd, win32.WM_SETICON, win32.ICON_SMALL, uintptr(icon))
	}

	a.taskbarCreated = win32.RegisterWindowMessage("TaskbarCreated")

	a.applyIcons()
	return a.messageLoop()
}

func (a *App) applyIcons() {
	a.mu.Lock()
	icons := append([]Icon(nil), a.icons...)
	a.mu.Unlock()

	wanted := make(map[string]bool, len(icons))
	for _, icon := range icons {
		wanted[icon.Name] = true
	}

	for name, nid := range a.nids {
		if wanted[name] {
			continue
		}
		_ = win32.ShellNotifyIcon(win32.NIM_DELETE, nid)
		delete(a.nids, name)
	}

	for _, icon := range icons {
		if nid, ok := a.nids[icon.Name]; ok {
			tooltip := win32.UTF16ToString(nid.SzTip[:])
			if nid.HIcon == icon.HIcon && tooltip == icon.Tooltip {
				continue
			}
			nid.HIcon = icon.HIcon
			win32.UTF16String(nid.SzTip[:], icon.Tooltip)
			_ = win32.ShellNotifyIcon(win32.NIM_MODIFY, nid)
			continue
		}

		a.next++
		nid := &win32.NOTIFYICONDATA{
			HWnd:             a.hwnd,
			UID:              a.next,
			UFlags:           win32.NIF_MESSAGE | win32.NIF_ICON | win32.NIF_TIP | win32.NIF_SHOWTIP | win32.NIF_GUID,
			UCallbackMessage: callbackMessage,
			HIcon:            icon.HIcon,
			GuidItem:         GUIDFor(icon.Name),
		}
		nid.CbSize = uint32(unsafe.Sizeof(*nid))
		win32.UTF16String(nid.SzTip[:], icon.Tooltip)

		if err := win32.ShellNotifyIcon(win32.NIM_ADD, nid); err != nil {
			a.log().Error("add tray icon", "name", icon.Name, "error", err)
			continue
		}
		nid.UTimeout = win32.NOTIFYICON_VERSION_4
		_ = win32.ShellNotifyIcon(win32.NIM_SETVERSION, nid)
		a.nids[icon.Name] = nid
	}
}

func (a *App) readdIcons() {
	for _, nid := range a.nids {
		if err := win32.ShellNotifyIcon(win32.NIM_ADD, nid); err != nil {
			continue
		}
		_ = win32.ShellNotifyIcon(win32.NIM_SETVERSION, nid)
	}
}

func (a *App) removeIcons() {
	for name, nid := range a.nids {
		_ = win32.ShellNotifyIcon(win32.NIM_DELETE, nid)
		delete(a.nids, name)
	}
}

// appIcon returns the application icon from the executable resources, or 0
// when the build has no resources.
func appIcon(instance win32.HINSTANCE) win32.HICON {
	hicon, err := win32.LoadIconResource(instance, "APP")
	if err != nil {
		return 0
	}
	return hicon
}

func (a *App) messageLoop() error {
	var msg win32.MSG
	for {
		ret := win32.GetMessage(&msg)
		switch ret {
		case -1:
			return errors.New("GetMessage failed")
		case 0:
			return nil
		}
		win32.TranslateMessage(&msg)
		win32.DispatchMessage(&msg)
	}
}

func (a *App) wndProc(hwnd win32.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	if a.taskbarCreated != 0 && msg == a.taskbarCreated {
		a.readdIcons()
		a.log().Info("explorer restarted", "icons", len(a.nids))
		return 0
	}

	switch msg {
	case stateMessage:
		a.applyIcons()
		return 0
	case reloadMessage:
		if a.options.OnReload != nil {
			a.options.OnReload()
		}
		return 0
	case win32.WM_CLOSE:
		_ = win32.DestroyWindow(hwnd)
		return 0
	case win32.WM_DESTROY:
		a.removeIcons()
		win32.PostQuitMessage(0)
		return 0
	case callbackMessage:
		switch uint32(lParam) & 0xFFFF {
		case win32.WM_RBUTTONUP, win32.WM_CONTEXTMENU:
			a.showMenu()
		}
		return 0
	}
	return win32.DefWindowProc(hwnd, msg, wParam, lParam)
}

func (a *App) showMenu() {
	a.mu.Lock()
	statuses := append([]Status(nil), a.statuses...)
	a.mu.Unlock()

	menu, err := win32.CreatePopupMenu()
	if err != nil {
		return
	}
	defer win32.DestroyMenu(menu)

	reveal := make(map[int]string, len(statuses))
	revealCommand := revealCommandBase
	for _, status := range statuses {
		text := status.Label
		if text == "" {
			text = status.ID
		}
		if status.Visible {
			_ = win32.AppendMenu(menu, win32.MF_STRING|win32.MF_GRAYED, 0, text)
			continue
		}
		_ = win32.AppendMenu(
			menu,
			win32.MF_STRING,
			uintptr(revealCommand),
			fmt.Sprintf("Show %q for 20 seconds", text),
		)
		reveal[revealCommand] = status.ID
		revealCommand++
	}
	if len(statuses) > 0 {
		_ = win32.AppendMenu(menu, win32.MF_SEPARATOR, 0, "")
	}
	autostartEnabled := a.options.AutostartEnabled != nil && a.options.AutostartEnabled()

	configMenu, menuErr := win32.CreatePopupMenu()
	if menuErr == nil {
		_ = win32.AppendMenu(configMenu, win32.MF_STRING, commandReload, "Reload config")
		_ = win32.AppendMenu(configMenu, win32.MF_STRING, commandOpenFile, "Open config.yaml")
		_ = win32.AppendMenu(menu, win32.MF_POPUP, uintptr(configMenu), "Config")
	}

	autostartFlags := uint32(win32.MF_STRING)
	if autostartEnabled {
		autostartFlags |= win32.MF_CHECKED
	}
	_ = win32.AppendMenu(menu, autostartFlags, commandAutostart, "Start at logon")

	helpMenu, menuErr := win32.CreatePopupMenu()
	if menuErr == nil {
		_ = win32.AppendMenu(helpMenu, win32.MF_STRING, commandAbout, "About Tray Beacon")
		_ = win32.AppendMenu(helpMenu, win32.MF_STRING, commandOpenRepo, "Open repository")
		_ = win32.AppendMenu(helpMenu, win32.MF_STRING, commandCopyRepo, "Copy repository URL")
		_ = win32.AppendMenu(menu, win32.MF_POPUP, uintptr(helpMenu), "Help")
	}

	_ = win32.AppendMenu(menu, win32.MF_STRING, commandExit, "Exit")

	pt, err := win32.GetCursorPos()
	if err != nil {
		return
	}
	win32.SetForegroundWindow(a.hwnd)
	command, err := win32.TrackPopupMenu(
		menu,
		win32.TPM_RIGHTBUTTON|win32.TPM_RETURNCMD|win32.TPM_NONOTIFY,
		pt.X, pt.Y, a.hwnd,
	)
	// Required so the menu closes when the user clicks elsewhere.
	_ = win32.PostMessage(a.hwnd, win32.WM_NULL, 0, 0)
	if err != nil {
		return
	}

	switch command {
	case commandExit:
		a.quit()
	case commandReload:
		if a.options.OnReload != nil {
			a.options.OnReload()
		}
	case commandOpenFile:
		if a.options.ConfigPath != "" {
			_ = win32.ShellExecuteOpen(a.options.ConfigPath)
		}
	case commandAutostart:
		if a.options.OnAutostart != nil {
			a.options.OnAutostart(!autostartEnabled)
		}
	case commandAbout:
		a.showAbout()
	case commandOpenRepo:
		if a.options.Repository != "" {
			_ = win32.ShellExecuteOpen(a.options.Repository)
		}
	case commandCopyRepo:
		if a.options.Repository != "" {
			_ = win32.SetClipboardText(a.hwnd, a.options.Repository)
		}
	default:
		if id, ok := reveal[command]; ok && a.options.OnReveal != nil {
			a.options.OnReveal(id)
		}
	}
}

func (a *App) showAbout() {
	version := a.options.Version
	if version == "" {
		version = "dev"
	}

	text := fmt.Sprintf(
		"Tray Beacon %s\n\n%s\n\nMIT License.\nIcons: Material Design Icons (Apache-2.0).\n\nConfig: %s\nLog:    %s",
		version,
		a.options.Repository,
		a.options.ConfigPath,
		a.options.LogPath,
	)
	_ = win32.MessageBox(a.hwnd, text, "About Tray Beacon", win32.MB_OK|win32.MB_ICONINFORMATION)
}

func (a *App) quit() {
	if a.hwnd != 0 {
		_ = win32.PostMessage(a.hwnd, win32.WM_CLOSE, 0, 0)
	}
}

func (a *App) log() *slog.Logger {
	if a.logger != nil {
		return a.logger
	}
	return slog.Default()
}

// SignalReload asks a running instance to reload its configuration.
func SignalReload() bool {
	hwnd, err := win32.FindWindow(WindowClass)
	if err != nil || hwnd == 0 {
		return false
	}
	return win32.PostMessage(hwnd, reloadMessage, 0, 0) == nil
}
