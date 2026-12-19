//go:build windows

// Package tray implements a pure-Go (CGO_ENABLED=0) Windows System Tray icon and native popup menu.
package tray

import (
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wmUser          = 0x0400
	wmTrayCallback  = wmUser + 102
	wmDestroy       = 0x0002
	wmClose         = 0x0010
	wmLButtonUp     = 0x0202
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205
	wmContextMenu   = 0x007B

	nimAdd    = 0x00000000
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	mfString    = 0x00000000
	mfSeparator = 0x00000800

	tpmRightButton = 0x0002
	tpmBottomAlign = 0x0020
	tpmReturnCmd   = 0x0100
	tpmNonotify    = 0x0080

	cmdOpenStudio = 1001
	cmdQuit       = 1002
)

var (
	modUser32   = windows.NewLazySystemDLL("user32.dll")
	modShell32  = windows.NewLazySystemDLL("shell32.dll")
	modKernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procRegisterClassExW         = modUser32.NewProc("RegisterClassExW")
	procUnregisterClassW         = modUser32.NewProc("UnregisterClassW")
	procCreateWindowExW          = modUser32.NewProc("CreateWindowExW")
	procDestroyWindow            = modUser32.NewProc("DestroyWindow")
	procDefWindowProcW           = modUser32.NewProc("DefWindowProcW")
	procGetMessageW              = modUser32.NewProc("GetMessageW")
	procTranslateMessage         = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW         = modUser32.NewProc("DispatchMessageW")
	procPostMessageW             = modUser32.NewProc("PostMessageW")
	procPostQuitMessage          = modUser32.NewProc("PostQuitMessage")
	procCreatePopupMenu          = modUser32.NewProc("CreatePopupMenu")
	procDestroyMenu              = modUser32.NewProc("DestroyMenu")
	procAppendMenuW              = modUser32.NewProc("AppendMenuW")
	procTrackPopupMenuEx         = modUser32.NewProc("TrackPopupMenuEx")
	procSetForegroundWindow      = modUser32.NewProc("SetForegroundWindow")
	procGetCursorPos             = modUser32.NewProc("GetCursorPos")
	procCreateIconFromResourceEx = modUser32.NewProc("CreateIconFromResourceEx")
	procDestroyIcon              = modUser32.NewProc("DestroyIcon")
	procShellNotifyIconW         = modShell32.NewProc("Shell_NotifyIconW")
	procGetModuleHandleW         = modKernel32.NewProc("GetModuleHandleW")
)

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type point struct{ X, Y int32 }

type msg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type notifyIconDataW struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
}

// Callbacks wires tray clicks back into slpress2appd.
type Callbacks struct {
	OnOpenStudio func()
	OnQuit       func()
}

// Host owns the hidden Win32 tray message window.
type Host struct {
	mu      sync.Mutex
	hwnd    uintptr
	hicon   uintptr
	cbs     Callbacks
	stopped chan struct{}
}

var (
	trayMu       sync.Mutex
	activeHost   *Host
	wndProcCBPtr = syscall.NewCallback(trayWndProc)
)

// Start launches the Win32 system tray message loop on a dedicated OS thread.
func Start(cbs Callbacks) (*Host, error) {
	h := &Host{
		cbs:     cbs,
		stopped: make(chan struct{}),
	}
	ready := make(chan error, 1)
	go h.runLoop(ready)
	if err := <-ready; err != nil {
		return nil, err
	}
	return h, nil
}

// Stop removes the tray icon and terminates the tray message loop.
func (h *Host) Stop() {
	if h == nil {
		return
	}
	h.mu.Lock()
	hwnd := h.hwnd
	h.mu.Unlock()
	if hwnd != 0 {
		_, _, _ = procPostMessageW.Call(hwnd, wmClose, 0, 0)
	}
	<-h.stopped
}

func (h *Host) runLoop(ready chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(h.stopped)

	className, _ := windows.UTF16PtrFromString("SleekLocalPress2AppTrayClass")
	hInst, _, _ := procGetModuleHandleW.Call(0)

	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   wndProcCBPtr,
		HInstance:     hInst,
		LpszClassName: className,
	}
	_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	defer procUnregisterClassW.Call(uintptr(unsafe.Pointer(className)), hInst)

	hwnd, _, err := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(className)),
		0, 0, 0, 0, 0, 0, 0, hInst, 0,
	)
	if hwnd == 0 {
		ready <- fmt.Errorf("CreateWindowExW tray: %w", err)
		return
	}

	var hicon uintptr
	if data, dim := AppIconResource(32); len(data) > 0 {
		hicon, _, _ = procCreateIconFromResourceEx.Call(
			uintptr(unsafe.Pointer(&data[0])),
			uintptr(len(data)),
			1, 0x00030000, uintptr(dim), uintptr(dim), 0,
		)
	}

	h.mu.Lock()
	h.hwnd = hwnd
	h.hicon = hicon
	h.mu.Unlock()

	trayMu.Lock()
	activeHost = h
	trayMu.Unlock()

	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwnd
	nid.UID = 1
	nid.UFlags = nifMessage | nifIcon | nifTip
	nid.UCallbackMessage = wmTrayCallback
	nid.HIcon = hicon
	tip, _ := windows.UTF16FromString("SleekLocal Press2App — Background Service")
	copy(nid.SzTip[:], tip)
	_, _, _ = procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))

	ready <- nil

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	_, _, _ = procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
	if hicon != 0 {
		_, _, _ = procDestroyIcon.Call(hicon)
	}
	trayMu.Lock()
	if activeHost == h {
		activeHost = nil
	}
	trayMu.Unlock()
}

func trayWndProc(hwnd uintptr, umsg uint32, wparam, lparam uintptr) uintptr {
	switch umsg {
	case wmTrayCallback:
		ev := uint32(lparam & 0xFFFF)
		switch ev {
		case wmLButtonDblClk, wmLButtonUp:
			trayMu.Lock()
			h := activeHost
			trayMu.Unlock()
			if h != nil && h.cbs.OnOpenStudio != nil {
				go h.cbs.OnOpenStudio()
			}
		case wmRButtonUp, wmContextMenu:
			showTrayMenu(hwnd)
		}
		return 0
	case wmClose:
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(umsg), wparam, lparam)
	return r
}

func showTrayMenu(hwnd uintptr) {
	trayMu.Lock()
	h := activeHost
	trayMu.Unlock()
	if h == nil {
		return
	}
	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	defer procDestroyMenu.Call(hMenu)

	openLbl, _ := windows.UTF16PtrFromString("Open SleekLocal Press2App")
	quitLbl, _ := windows.UTF16PtrFromString("Quit Background Service")
	_, _, _ = procAppendMenuW.Call(hMenu, mfString, cmdOpenStudio, uintptr(unsafe.Pointer(openLbl)))
	_, _, _ = procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)
	_, _, _ = procAppendMenuW.Call(hMenu, mfString, cmdQuit, uintptr(unsafe.Pointer(quitLbl)))

	var pt point
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	_, _, _ = procSetForegroundWindow.Call(hwnd)
	cmd, _, _ := procTrackPopupMenuEx.Call(
		hMenu,
		tpmRightButton|tpmBottomAlign|tpmReturnCmd|tpmNonotify,
		uintptr(pt.X),
		uintptr(pt.Y),
		hwnd,
		0,
	)
	switch cmd {
	case cmdOpenStudio:
		if h.cbs.OnOpenStudio != nil {
			go h.cbs.OnOpenStudio()
		}
	case cmdQuit:
		if h.cbs.OnQuit != nil {
			go h.cbs.OnQuit()
		}
	}
}
