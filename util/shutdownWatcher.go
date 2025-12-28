package util

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/lxn/win"
)

type EventType int

const (
	EventQueryEndSession EventType = iota
	EventEndSession
)

type EventCallback func(event EventType)

var callback EventCallback

var (
	className, _ = syscall.UTF16PtrFromString("ShutdownWatcherWindowClass")
)

func wndProc(hwnd win.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case win.WM_QUERYENDSESSION:
		if callback != nil {
			callback(EventQueryEndSession)
		}
		return 1 // allow shutdown
	case win.WM_ENDSESSION:
		if wParam != 0 && callback != nil {
			callback(EventEndSession)
		}
		return 0
	case win.WM_DESTROY:
		win.PostQuitMessage(0)
		return 0
	}
	return win.DefWindowProc(hwnd, msg, wParam, lParam)
}

func StartShutdownWatcher(cb EventCallback) error {
	callback = cb

	hInstance := win.GetModuleHandle(nil)

	var wc win.WNDCLASSEX
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	wc.LpfnWndProc = syscall.NewCallback(wndProc)
	wc.HInstance = hInstance
	wc.LpszClassName = className

	if win.RegisterClassEx(&wc) == 0 {
		return fmt.Errorf("failed to register window class")
	}

	hwnd := win.CreateWindowEx(
		0,
		className,
		syscall.StringToUTF16Ptr("ShutdownWatcherHiddenWindow"),
		0,
		0, 0, 0, 0,
		0, 0,
		hInstance,
		nil,
	)

	if hwnd == 0 {
		return fmt.Errorf("failed to create window")
	}

	go func() {
		var msg win.MSG
		for {
			ret := win.GetMessage(&msg, 0, 0, 0)
			if ret == 0 || ret == -1 {
				break
			}
			win.TranslateMessage(&msg)
			win.DispatchMessage(&msg)
		}
	}()

	return nil
}
