package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

// One user-visible shortcut shared by installed and portable copies.
// Windows resolves the current user's Startup folder, including redirection.
const startupFile = "YearFlow - AutoStart.lnk"

type startupLink struct{ file, exe string }

func currentStartup() (startupLink, error) {
	exe, err := os.Executable()
	if err != nil {
		return startupLink{}, err
	}
	var dir [260]uint16
	const csidlStartup = 7
	r, _, _ := startupFolder.Call(0, csidlStartup, 0, 0, uintptr(unsafe.Pointer(&dir[0])))
	if int32(r) != 0 || dir[0] == 0 {
		return startupLink{}, fmt.Errorf("Startup folder unavailable (0x%08x)", uint32(r))
	}
	return startupLink{filepath.Join(syscall.UTF16ToString(dir[:]), startupFile), exe}, nil
}

func (s startupLink) enabled() (bool, error) {
	info, err := os.Lstat(s.file)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, errors.New("unexpected Startup entry")
	}
	target, err := s.shortcut(false)
	if err != nil {
		return false, err
	}
	return strings.EqualFold(filepath.Clean(target), filepath.Clean(s.exe)), nil
}

func (s startupLink) set(enable bool) error {
	active, err := s.enabled()
	if err != nil || active == enable {
		return err
	}
	if !enable {
		return os.Remove(s.file)
	}
	// A moved portable copy can take over the same shortcut on request.
	if _, err = s.shortcut(true); err != nil {
		return err
	}
	active, err = s.enabled()
	if err != nil {
		return err
	}
	if !active {
		return errors.New("shortcut verification failed")
	}
	return nil
}

var (
	startupFolder  = shell.NewProc("SHGetFolderPathW")
	ole            = syscall.NewLazyDLL("ole32.dll")
	coInit         = ole.NewProc("CoInitializeEx")
	coDone         = ole.NewProc("CoUninitialize")
	coCreate       = ole.NewProc("CoCreateInstance")
	shellLinkClass = syscall.GUID{Data1: 0x00021401, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	shellLinkIID   = syscall.GUID{Data1: 0x000214f9, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	persistFileIID = syscall.GUID{Data1: 0x0000010b, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
)

// Slots follow the Windows SDK IShellLinkW and IPersistFile interfaces.
type unknownVTable struct{ query, addRef, release uintptr }
type shellLinkVTable struct {
	unknownVTable
	getPath uintptr
	_       [16]uintptr
	setPath uintptr
}
type persistFileVTable struct {
	unknownVTable
	getClassID, isDirty, load, save uintptr
}

func comResult(op string, hr uintptr) error {
	if int32(hr) < 0 {
		return fmt.Errorf("%s (0x%08x)", op, uint32(hr))
	}
	return nil
}

// Load or save via the Windows shell. No scripts or command interpreters are
// involved, and paths containing spaces and Unicode are passed as UTF-16.
func (s startupLink) shortcut(save bool) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := coInit.Call(0, 2) // COINIT_APARTMENTTHREADED
	if int32(hr) >= 0 {
		defer coDone.Call()
	} else if uint32(hr) != 0x80010106 {
		return "", comResult("CoInitializeEx", hr)
	}
	var link **shellLinkVTable
	hr, _, _ = coCreate.Call(uintptr(unsafe.Pointer(&shellLinkClass)), 0, 1, uintptr(unsafe.Pointer(&shellLinkIID)), uintptr(unsafe.Pointer(&link)))
	if err := comResult("IShellLinkW", hr); err != nil {
		return "", err
	}
	obj := uintptr(unsafe.Pointer(link))
	defer syscall.SyscallN((*link).release, obj)
	var file **persistFileVTable
	hr, _, _ = syscall.SyscallN((*link).query, obj, uintptr(unsafe.Pointer(&persistFileIID)), uintptr(unsafe.Pointer(&file)))
	if err := comResult("IPersistFile", hr); err != nil {
		return "", err
	}
	stream := uintptr(unsafe.Pointer(file))
	defer syscall.SyscallN((*file).release, stream)
	path := wide(s.file)
	if save {
		hr, _, _ = syscall.SyscallN((*link).setPath, obj, uintptr(unsafe.Pointer(wide(s.exe))))
		if err := comResult("SetPath", hr); err != nil {
			return "", err
		}
		hr, _, _ = syscall.SyscallN((*file).save, stream, uintptr(unsafe.Pointer(path)), 1)
		return s.exe, comResult("Save", hr)
	}
	hr, _, _ = syscall.SyscallN((*file).load, stream, uintptr(unsafe.Pointer(path)), 0)
	if err := comResult("Load", hr); err != nil {
		return "", err
	}
	var target [32768]uint16
	hr, _, _ = syscall.SyscallN((*link).getPath, obj, uintptr(unsafe.Pointer(&target[0])), uintptr(len(target)), 0, 0)
	if err := comResult("GetPath", hr); err != nil {
		return "", err
	}
	return syscall.UTF16ToString(target[:]), nil
}

func (a *application) toggleStartup() {
	s, err := currentStartup()
	if err == nil {
		var on bool
		on, err = s.enabled()
		if err == nil {
			err = s.set(!on)
		}
	}
	if err != nil {
		msg := a.tr("无法更改开机自启动。请检查 Windows 启动文件夹。", "Could not change startup. Check your Windows Startup folder.")
		messageBox.Call(a.hwnd, uintptr(unsafe.Pointer(wide(msg+"\n"+err.Error()))), uintptr(unsafe.Pointer(wide(appTitle))), 0x30)
	}
}
