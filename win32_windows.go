package main

import (
	"syscall"
	"unsafe"
)

// Native structures here use the 64-bit Windows ABI.
type rect struct{ Left, Top, Right, Bottom int32 }
type monitorInfo struct {
	Size         uint32
	Bounds, Work rect
	Flags        uint32
}
type windowClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	Extra, WindowExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
	SmallIcon                          uintptr
}
type message struct {
	Window  uintptr
	ID      uint32
	W, L    uintptr
	Time    uint32
	At      point
	Private uint32
}
type notifyData struct {
	Size                uint32
	Window              uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Timeout             uint32
	Title               [64]uint16
	InfoFlags           uint32
	Guid                [16]byte
	BalloonIcon         uintptr
}

var (
	user             = syscall.NewLazyDLL("user32.dll")
	kernel           = syscall.NewLazyDLL("kernel32.dll")
	shell            = syscall.NewLazyDLL("shell32.dll")
	gdi              = syscall.NewLazyDLL("gdi32.dll")
	moduleHandle     = kernel.NewProc("GetModuleHandleW")
	tickCount        = kernel.NewProc("GetTickCount64")
	uiLanguage       = kernel.NewProc("GetUserDefaultUILanguage")
	createMutex      = kernel.NewProc("CreateMutexW")
	closeHandle      = kernel.NewProc("CloseHandle")
	findWindow       = user.NewProc("FindWindowW")
	setDPIAware      = user.NewProc("SetProcessDpiAwarenessContext")
	getDPI           = user.NewProc("GetDpiForWindow")
	registerClass    = user.NewProc("RegisterClassExW")
	registerMessage  = user.NewProc("RegisterWindowMessageW")
	createWindow     = user.NewProc("CreateWindowExW")
	destroyWindow    = user.NewProc("DestroyWindow")
	getMessage       = user.NewProc("GetMessageW")
	translateMessage = user.NewProc("TranslateMessage")
	dispatchMessage  = user.NewProc("DispatchMessageW")
	defWindowProc    = user.NewProc("DefWindowProcW")
	postQuit         = user.NewProc("PostQuitMessage")
	postMessage      = user.NewProc("PostMessageW")
	setTimer         = user.NewProc("SetTimer")
	killTimer        = user.NewProc("KillTimer")
	setWindowPos     = user.NewProc("SetWindowPos")
	setWindowLong    = user.NewProc("SetWindowLongPtrW")
	showWindow       = user.NewProc("ShowWindow")
	updateLayered    = user.NewProc("UpdateLayeredWindow")
	getCursor        = user.NewProc("GetCursorPos")
	loadCursor       = user.NewProc("LoadCursorW")
	setCursor        = user.NewProc("SetCursor")
	loadIcon         = user.NewProc("LoadImageW")
	setCapture       = user.NewProc("SetCapture")
	releaseCapture   = user.NewProc("ReleaseCapture")
	trackMouse       = user.NewProc("TrackMouseEvent")
	monitorFromRect  = user.NewProc("MonitorFromRect")
	getMonitorInfo   = user.NewProc("GetMonitorInfoW")
	foreground       = user.NewProc("SetForegroundWindow")
	createMenu       = user.NewProc("CreatePopupMenu")
	appendMenu       = user.NewProc("AppendMenuW")
	popupMenu        = user.NewProc("TrackPopupMenu")
	destroyMenu      = user.NewProc("DestroyMenu")
	notifyIcon       = shell.NewProc("Shell_NotifyIconW")
	beep             = user.NewProc("MessageBeep")
	messageBox       = user.NewProc("MessageBoxW")
	createDC         = gdi.NewProc("CreateCompatibleDC")
	createDIB        = gdi.NewProc("CreateDIBSection")
	deleteDC         = gdi.NewProc("DeleteDC")
	selectObject     = gdi.NewProc("SelectObject")
	deleteObject     = gdi.NewProc("DeleteObject")
	createFont       = gdi.NewProc("CreateFontW")
	textColor        = gdi.NewProc("SetTextColor")
	backColor        = gdi.NewProc("SetBkColor")
	textOut          = gdi.NewProc("TextOutW")
	flushGDI         = gdi.NewProc("GdiFlush")
)

func wide(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func cursorPos() point {
	var p point
	getCursor.Call(uintptr(unsafe.Pointer(&p)))
	return p
}

// A top-down BGRA DIB can be selected into a memory DC and written to directly.
type surface struct {
	dc, bitmap, old uintptr
	pixels          []byte
}

func newSurface(w, h int) *surface {
	header := [10]uint32{40, uint32(w), uint32(-h), 32<<16 | 1}
	dc, _, _ := createDC.Call(0)
	if dc == 0 {
		return nil
	}
	var data *byte
	bmp, _, _ := createDIB.Call(dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&data)), 0, 0)
	if bmp == 0 {
		deleteDC.Call(dc)
		return nil
	}
	old, _, _ := selectObject.Call(dc, bmp)
	return &surface{dc, bmp, old, unsafe.Slice(data, w*h*4)}
}

func (b *surface) close() {
	selectObject.Call(b.dc, b.old)
	deleteObject.Call(b.bitmap)
	deleteDC.Call(b.dc)
}

func (b *surface) present(hwnd uintptr, at, dimensions point, rgba []byte, opacity int) bool {
	for i := 0; i < len(rgba); i += 4 {
		b.pixels[i], b.pixels[i+1], b.pixels[i+2], b.pixels[i+3] = rgba[i+2], rgba[i+1], rgba[i], rgba[i+3]
	}
	blend := [4]byte{0, 0, byte(opacity * 255 / 100), 1}
	var origin point
	ok, _, _ := updateLayered.Call(hwnd, 0, uintptr(unsafe.Pointer(&at)), uintptr(unsafe.Pointer(&dimensions)),
		b.dc, uintptr(unsafe.Pointer(&origin)), 0, uintptr(unsafe.Pointer(&blend)), 2)
	return ok != 0
}
