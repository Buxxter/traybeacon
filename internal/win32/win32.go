// Package win32 contains the minimal set of Windows API bindings used by the
// traybeacon application. It is intentionally small: only the calls that
// the notifier and the hidden window need.
package win32

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Handle types.
type (
	HWND      uintptr
	HICON     uintptr
	HMENU     uintptr
	HINSTANCE uintptr
	WPARAM    uintptr
	LPARAM    uintptr
	LRESULT   uintptr
	ATOM      uint16
)

// Window messages and menu flags.
const (
	WM_NULL        = 0x0000
	WM_DESTROY     = 0x0002
	WM_CLOSE       = 0x0010
	WM_COMMAND     = 0x0111
	WM_CONTEXTMENU = 0x007B
	WM_SETICON     = 0x0080
	WM_APP         = 0x8000

	ICON_SMALL = 0
	ICON_BIG   = 1

	WM_LBUTTONUP = 0x0202
	WM_RBUTTONUP = 0x0205

	TPM_RIGHTBUTTON = 0x0002
	TPM_RETURNCMD   = 0x0100
	TPM_NONOTIFY    = 0x0080

	MF_STRING    = 0x0000
	MF_GRAYED    = 0x0001
	MF_CHECKED   = 0x0008
	MF_POPUP     = 0x0010
	MF_SEPARATOR = 0x0800

	MB_OK              = 0x00000000
	MB_ICONINFORMATION = 0x00000040

	IDI_APPLICATION = 32512
	IDI_INFORMATION = 32516
)

// Shell_NotifyIcon actions and flags.
const (
	NIM_ADD        = 0x00000000
	NIM_MODIFY     = 0x00000001
	NIM_DELETE     = 0x00000002
	NIM_SETVERSION = 0x00000004

	NIF_MESSAGE = 0x00000001
	NIF_ICON    = 0x00000002
	NIF_TIP     = 0x00000004
	NIF_GUID    = 0x00000020
	NIF_SHOWTIP = 0x00000080

	NOTIFYICON_VERSION_4 = 4
)

// POINT is a Win32 POINT.
type POINT struct {
	X, Y int32
}

// GUID is a Win32 GUID (RFC 4122 UUID layout).
type GUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

// WNDCLASSEX is the extended window class structure.
type WNDCLASSEX struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     HINSTANCE
	HIcon         HICON
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       HICON
}

// MSG is a Win32 message.
type MSG struct {
	HWnd    HWND
	Message uint32
	WParam  WPARAM
	LParam  LPARAM
	Time    uint32
	Pt      POINT
	Private uint32
}

// NOTIFYICONDATA is NOTIFYICONDATAW (version 4 layout).
type NOTIFYICONDATA struct {
	CbSize           uint32
	HWnd             HWND
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            HICON
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UTimeout         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         GUID
	HBalloonIcon     HICON
}

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procRegisterClassExW       = user32.NewProc("RegisterClassExW")
	procCreateWindowExW        = user32.NewProc("CreateWindowExW")
	procDefWindowProcW         = user32.NewProc("DefWindowProcW")
	procGetMessageW            = user32.NewProc("GetMessageW")
	procTranslateMessage       = user32.NewProc("TranslateMessage")
	procDispatchMessageW       = user32.NewProc("DispatchMessageW")
	procPostQuitMessage        = user32.NewProc("PostQuitMessage")
	procDestroyWindow          = user32.NewProc("DestroyWindow")
	procRegisterWindowMessageW = user32.NewProc("RegisterWindowMessageW")
	procCreatePopupMenu        = user32.NewProc("CreatePopupMenu")
	procAppendMenuW            = user32.NewProc("AppendMenuW")
	procTrackPopupMenuEx       = user32.NewProc("TrackPopupMenuEx")
	procDestroyMenu            = user32.NewProc("DestroyMenu")
	procSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	procPostMessageW           = user32.NewProc("PostMessageW")
	procGetCursorPos           = user32.NewProc("GetCursorPos")
	procLoadIconW              = user32.NewProc("LoadIconW")
	procFindWindowW            = user32.NewProc("FindWindowW")
	procMessageBoxW            = user32.NewProc("MessageBoxW")
	procSendMessageW           = user32.NewProc("SendMessageW")
	procSetAppUserModelID      = shell32.NewProc("SetCurrentProcessExplicitAppUserModelID")
	procDestroyIcon            = user32.NewProc("DestroyIcon")
	procCreateIconFromResource = user32.NewProc("CreateIconFromResourceEx")

	procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
	procShellExecuteW    = shell32.NewProc("ShellExecuteW")
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")

	procOpenClipboard    = user32.NewProc("OpenClipboard")
	procEmptyClipboard   = user32.NewProc("EmptyClipboard")
	procSetClipboardData = user32.NewProc("SetClipboardData")
	procCloseClipboard   = user32.NewProc("CloseClipboard")
	procGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	procGlobalLock       = kernel32.NewProc("GlobalLock")
	procGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	procGlobalFree       = kernel32.NewProc("GlobalFree")
	procRtlMoveMemory    = kernel32.NewProc("RtlMoveMemory")
)

// Clipboard constants.
const (
	CF_UNICODETEXT = 13
	GMEM_MOVEABLE  = 0x0002
)

// SW_SHOWNORMAL is the window state used by ShellExecute.
const SW_SHOWNORMAL = 1

// GetModuleHandle returns the module handle of the current executable.
func GetModuleHandle() (HINSTANCE, error) {
	r1, _, err := procGetModuleHandleW.Call(0)
	if r1 == 0 {
		return 0, err
	}
	return HINSTANCE(r1), nil
}

// RegisterClassEx registers a window class.
func RegisterClassEx(class *WNDCLASSEX) (ATOM, error) {
	r1, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(class)))
	if r1 == 0 {
		return 0, err
	}
	return ATOM(r1), nil
}

// CreateWindowEx creates a top-level window. The window is not shown.
func CreateWindowEx(className, title string, style uint32, instance HINSTANCE) (HWND, error) {
	classPtr, err := windows.UTF16PtrFromString(className)
	if err != nil {
		return 0, err
	}
	titlePtr, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return 0, err
	}
	r1, _, callErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(classPtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		uintptr(style),
		0, 0, 0, 0,
		0, 0,
		uintptr(instance),
		0,
	)
	if r1 == 0 {
		return 0, callErr
	}
	return HWND(r1), nil
}

// DefWindowProc is the default window procedure.
func DefWindowProc(hwnd HWND, msg uint32, wParam, lParam uintptr) uintptr {
	r1, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return r1
}

// GetMessage retrieves a message from the thread queue. It returns 0 on
// WM_QUIT and -1 on error.
func GetMessage(msg *MSG) int32 {
	r1, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(msg)), 0, 0, 0)
	return int32(r1)
}

// TranslateMessage translates key messages.
func TranslateMessage(msg *MSG) {
	procTranslateMessage.Call(uintptr(unsafe.Pointer(msg)))
}

// DispatchMessage dispatches a message to the window procedure.
func DispatchMessage(msg *MSG) {
	procDispatchMessageW.Call(uintptr(unsafe.Pointer(msg)))
}

// PostQuitMessage posts WM_QUIT to the thread queue.
func PostQuitMessage(code int32) {
	procPostQuitMessage.Call(uintptr(code))
}

// DestroyWindow destroys a window.
func DestroyWindow(hwnd HWND) error {
	r1, _, err := procDestroyWindow.Call(uintptr(hwnd))
	if r1 == 0 {
		return err
	}
	return nil
}

// RegisterWindowMessage registers a system-wide message name.
func RegisterWindowMessage(name string) uint32 {
	namePtr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0
	}
	r1, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(namePtr)))
	return uint32(r1)
}

// CreatePopupMenu creates an empty popup menu.
func CreatePopupMenu() (HMENU, error) {
	r1, _, err := procCreatePopupMenu.Call()
	if r1 == 0 {
		return 0, err
	}
	return HMENU(r1), nil
}

// AppendMenu appends an item to a menu.
func AppendMenu(menu HMENU, flags uint32, id uintptr, text string) error {
	textPtr, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return err
	}
	r1, _, callErr := procAppendMenuW.Call(
		uintptr(menu), uintptr(flags), id, uintptr(unsafe.Pointer(textPtr)),
	)
	if r1 == 0 {
		return callErr
	}
	return nil
}

// TrackPopupMenu displays a popup menu and returns the selected command.
func TrackPopupMenu(menu HMENU, flags uint32, x, y int32, hwnd HWND) (int, error) {
	r1, _, err := procTrackPopupMenuEx.Call(
		uintptr(menu), uintptr(flags), uintptr(x), uintptr(y), uintptr(hwnd), 0,
	)
	if r1 == 0 {
		return 0, err
	}
	return int(r1), nil
}

// DestroyMenu destroys a menu.
func DestroyMenu(menu HMENU) error {
	r1, _, err := procDestroyMenu.Call(uintptr(menu))
	if r1 == 0 {
		return err
	}
	return nil
}

// SetForegroundWindow brings a window to the foreground.
func SetForegroundWindow(hwnd HWND) {
	procSetForegroundWindow.Call(uintptr(hwnd))
}

// PostMessage posts a message to a window queue.
func PostMessage(hwnd HWND, msg uint32, wParam, lParam uintptr) error {
	r1, _, err := procPostMessageW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	if r1 == 0 {
		return err
	}
	return nil
}

// GetCursorPos returns the cursor position in screen coordinates.
func GetCursorPos() (POINT, error) {
	var pt POINT
	r1, _, err := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if r1 == 0 {
		return POINT{}, err
	}
	return pt, nil
}

// LoadIcon loads a system icon by its resource identifier.
func LoadIcon(instance HINSTANCE, id uintptr) (HICON, error) {
	r1, _, err := procLoadIconW.Call(uintptr(instance), id)
	if r1 == 0 {
		return 0, err
	}
	return HICON(r1), nil
}

// LoadIconResource loads an icon from the executable's resources by name.
func LoadIconResource(instance HINSTANCE, name string) (HICON, error) {
	namePtr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}
	r1, _, callErr := procLoadIconW.Call(
		uintptr(instance),
		uintptr(unsafe.Pointer(namePtr)),
	)
	if r1 == 0 {
		return 0, callErr
	}
	return HICON(r1), nil
}

// ShellNotifyIcon adds, modifies or deletes a notification area icon.
func ShellNotifyIcon(action uint32, data *NOTIFYICONDATA) error {
	r1, _, err := procShellNotifyIconW.Call(uintptr(action), uintptr(unsafe.Pointer(data)))
	if r1 == 0 {
		return err
	}
	return nil
}

// CreateIconFromResource builds an icon from PNG data and returns its handle.
// The caller owns the handle and must call DestroyIcon.
func CreateIconFromResource(png []byte, width, height int) (HICON, error) {
	if len(png) == 0 {
		return 0, errors.New("empty icon data")
	}
	r1, _, err := procCreateIconFromResource.Call(
		uintptr(unsafe.Pointer(&png[0])),
		uintptr(len(png)),
		1, // fIcon
		0x00030000,
		uintptr(int32(width)),
		uintptr(int32(height)),
		0,
	)
	if r1 == 0 {
		return 0, err
	}
	return HICON(r1), nil
}

// DestroyIcon releases an icon created by CreateIconFromResource.
func DestroyIcon(icon HICON) {
	if icon != 0 {
		procDestroyIcon.Call(uintptr(icon))
	}
}

// CreateMutex creates or opens a named mutex and reports whether it already
// existed.
func CreateMutex(name string) (windows.Handle, bool, error) {
	namePtr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, false, err
	}
	handle, err := windows.CreateMutex(nil, false, namePtr)
	if err != nil {
		if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
			return handle, true, nil
		}
		return 0, false, err
	}
	return handle, false, nil
}

// CloseHandle closes a kernel handle.
func CloseHandle(handle windows.Handle) {
	_ = windows.CloseHandle(handle)
}

// SetClipboardText copies text to the Windows clipboard.
func SetClipboardText(hwnd HWND, text string) error {
	utf16, err := windows.UTF16FromString(text)
	if err != nil {
		return err
	}

	if r1, _, callErr := procOpenClipboard.Call(uintptr(hwnd)); r1 == 0 {
		return callErr
	}
	defer procCloseClipboard.Call()

	if r1, _, callErr := procEmptyClipboard.Call(); r1 == 0 {
		return callErr
	}

	size := uintptr(len(utf16) * 2)
	handle, _, allocErr := procGlobalAlloc.Call(GMEM_MOVEABLE, size)
	if handle == 0 {
		return allocErr
	}

	ptr, _, _ := procGlobalLock.Call(handle)
	if ptr == 0 {
		procGlobalFree.Call(handle)
		return errors.New("GlobalLock failed")
	}
	procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&utf16[0])), size)
	procGlobalUnlock.Call(handle)

	if r1, _, setErr := procSetClipboardData.Call(CF_UNICODETEXT, handle); r1 == 0 {
		procGlobalFree.Call(handle)
		return setErr
	}
	return nil
}

// SendMessage sends a message to a window and waits for it to be processed.
func SendMessage(hwnd HWND, msg uint32, wParam, lParam uintptr) uintptr {
	r1, _, _ := procSendMessageW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return r1
}

// SetAppUserModelID sets the explicit AppUserModelID of the process, so that
// the shell uses a stable application identity (icon, grouping).
func SetAppUserModelID(id string) error {
	idPtr, err := windows.UTF16PtrFromString(id)
	if err != nil {
		return err
	}
	result, _, callErr := procSetAppUserModelID.Call(uintptr(unsafe.Pointer(idPtr)))
	if int32(result) != 0 {
		return fmt.Errorf("SetCurrentProcessExplicitAppUserModelID failed: HRESULT 0x%08x", uint32(result))
	}
	return callErr
}

// MessageBox displays a modal message box.
func MessageBox(hwnd HWND, text, caption string, flags uint32) error {
	textPtr, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return err
	}
	captionPtr, err := windows.UTF16PtrFromString(caption)
	if err != nil {
		return err
	}
	r1, _, callErr := procMessageBoxW.Call(
		uintptr(hwnd),
		uintptr(unsafe.Pointer(textPtr)),
		uintptr(unsafe.Pointer(captionPtr)),
		uintptr(flags),
	)
	if r1 == 0 {
		return callErr
	}
	return nil
}

// FindWindow finds a top-level window by class name.
func FindWindow(className string) (HWND, error) {
	classPtr, err := windows.UTF16PtrFromString(className)
	if err != nil {
		return 0, err
	}
	r1, _, callErr := procFindWindowW.Call(uintptr(unsafe.Pointer(classPtr)), 0)
	if r1 == 0 {
		return 0, callErr
	}
	return HWND(r1), nil
}

// ShellExecuteOpen opens a file with its associated application.
func ShellExecuteOpen(path string) error {
	verb, err := UTF16Ptr("open")
	if err != nil {
		return err
	}
	file, err := UTF16Ptr(path)
	if err != nil {
		return err
	}
	r1, _, callErr := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(file)),
		0, 0,
		SW_SHOWNORMAL,
	)
	if r1 <= 32 {
		return callErr
	}
	return nil
}

// UTF16ToString converts a NUL-terminated UTF-16 buffer to a string.
func UTF16ToString(buf []uint16) string {
	return windows.UTF16ToString(buf)
}

// UTF16Ptr converts a string to a NUL-terminated UTF-16 pointer.
func UTF16Ptr(s string) (*uint16, error) {
	return windows.UTF16PtrFromString(s)
}

// UTF16String copies s into a fixed-size UTF-16 buffer and NUL-terminates it.
func UTF16String(dst []uint16, s string) {
	if len(dst) == 0 {
		return
	}
	src := windows.StringToUTF16(s)
	n := copy(dst, src)
	if n > 0 && dst[n-1] == 0 {
		n--
	}
	if n < len(dst) {
		dst[n] = 0
	}
}
