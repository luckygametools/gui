package util

import (
	"fmt"
	"github.com/energye/golcl/lcl/types/colors"
	"github.com/lxn/win"
	"golang.org/x/sys/windows"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	gdi32                 = syscall.NewLazyDLL("gdi32.dll")
	gdiplus               = syscall.NewLazyDLL("gdiplus.dll")
	ole32                 = syscall.NewLazyDLL("ole32.dll")
	createStreamOnHGlobal = ole32.NewProc("CreateStreamOnHGlobal")

	createCompatibleDC              = gdi32.NewProc("CreateCompatibleDC")
	createCompatibleBitmap          = gdi32.NewProc("CreateCompatibleBitmap")
	selectObject                    = gdi32.NewProc("SelectObject")
	deleteObject                    = gdi32.NewProc("DeleteObject")
	deleteDC                        = gdi32.NewProc("DeleteDC")
	gdipCreateFromHDC               = gdiplus.NewProc("GdipCreateFromHDC")
	gdipDisposeImage                = gdiplus.NewProc("GdipDisposeImage")
	gdipDrawImageI                  = gdiplus.NewProc("GdipDrawImageI")
	gdiplusStartup                  = gdiplus.NewProc("GdiplusStartup")
	gdiplusShutdown                 = gdiplus.NewProc("GdiplusShutdown")
	gdipDeleteGraphics              = gdiplus.NewProc("GdipDeleteGraphics")
	gdipReleaseDC                   = gdiplus.NewProc("GdipReleaseDC")
	gdipGetDC                       = gdiplus.NewProc("GdipGetDC")
	gdipFlush                       = gdiplus.NewProc("GdipFlush")
	gdipLoadImageFromFileICM        = gdiplus.NewProc("GdipLoadImageFromFileICM")
	gdipLoadImageFromStreamICM      = gdiplus.NewProc("GdipLoadImageFromStreamICM")
	gdipImageGetFrameDimensionsList = gdiplus.NewProc("GdipImageGetFrameDimensionsList")
	gdipImageGetFrameCount          = gdiplus.NewProc("GdipImageGetFrameCount")
	gdipGetImageWidth               = gdiplus.NewProc("GdipGetImageWidth")
	gdipGetImageHeight              = gdiplus.NewProc("GdipGetImageHeight")
	gdipImageSelectActiveFrame      = gdiplus.NewProc("GdipImageSelectActiveFrame")
	gdipDrawImage                   = gdiplus.NewProc("GdipDrawImage")
	gdipGraphicsClear               = gdiplus.NewProc("GdipGraphicsClear")
	gdipCreateBitmapFromHBITMAP     = gdiplus.NewProc("GdipCreateBitmapFromHBITMAP")
)

type GdiplusStartupInput struct {
	GdiplusVersion           uint32
	DebugEventCallback       uintptr
	SuppressBackgroundThread int32
	SuppressExternalCodecs   int32
}

func GdiplusStartup(token *uintptr) uintptr {
	var gdiplusStartupInput GdiplusStartupInput
	gdiplusStartupInput.GdiplusVersion = 1
	ret, _, _ := gdiplusStartup.Call(uintptr(unsafe.Pointer(token)), uintptr(unsafe.Pointer(&gdiplusStartupInput)), uintptr(unsafe.Pointer(nil)))
	return ret
}

func GdiplusShutdown(token uintptr) uintptr {
	ret, _, _ := gdiplusShutdown.Call(token)
	return ret
}

type IStream struct {
	vtbl *IStreamVtbl
}

type IStreamVtbl struct {
	QueryInterface uintptr
	AddRef         uintptr
	Release        uintptr
	Read           uintptr
	Write          uintptr
	Seek           uintptr
	SetSize        uintptr
	CopyTo         uintptr
	Commit         uintptr
	Revert         uintptr
	LockRegion     uintptr
	UnlockRegion   uintptr
	Stat           uintptr
	Clone          uintptr
}

func (s *IStream) Release() {
	syscall.Syscall(s.vtbl.Release, 1, uintptr(unsafe.Pointer(s)), 0, 0)
}

func LoadImageFromStreamICM(gifBytes []byte, img uintptr) (win.HGLOBAL, error) {
	fileSize := len(gifBytes)
	// Create an HGLOBAL memory block and copy the file data into it
	hGlobal := win.GlobalAlloc(win.GMEM_MOVEABLE, uintptr(fileSize))
	if hGlobal == 0 {
		return 0, fmt.Errorf("GlobalAlloc failed")
	}
	//defer win.GlobalFree(hGlobal)

	globalLock := win.GlobalLock(hGlobal)
	if uintptr(globalLock) == 0 {
		return hGlobal, fmt.Errorf("GlobalLock failed")
	}
	defer win.GlobalUnlock(hGlobal)

	copy((*[1 << 30]byte)(globalLock)[:fileSize], gifBytes)

	// Create a stream on the HGLOBAL memory block
	var stream *IStream
	hr, _, _ := createStreamOnHGlobal.Call(uintptr(hGlobal), 1, uintptr(unsafe.Pointer(&stream)))
	if hr != 0 {
		return hGlobal, fmt.Errorf("CreateStreamOnHGlobal failed with HRESULT: 0x%X", hr)
	}

	ret, _, err := gdipLoadImageFromStreamICM.Call(uintptr(unsafe.Pointer(stream)), img)
	if ret != 0 {
		return hGlobal, err
	}

	return hGlobal, nil
}

func ShowSplashScreenWithFile(imgPath string, hwnd *win.HWND) error {
	var gdiplusToken uintptr
	GdiplusStartup(&gdiplusToken)
	defer GdiplusShutdown(gdiplusToken)

	var img uintptr
	// Load and display the GIF image
	filePath := syscall.StringToUTF16Ptr(imgPath)
	ret, _, _ := gdipLoadImageFromFileICM.Call(uintptr(unsafe.Pointer(filePath)), uintptr(unsafe.Pointer(&img)))
	if ret != 0 {
		return fmt.Errorf("gdipLoadImageFromFileICM code:%d", ret)
	}

	defer gdipDisposeImage.Call(img)

	return showSplashScreen(img, hwnd)
}
func ShowSplashScreenWithData(imgData []byte, hwnd *win.HWND) error {
	var gdiplusToken uintptr
	GdiplusStartup(&gdiplusToken)
	defer GdiplusShutdown(gdiplusToken)

	var img uintptr
	hGlobal, err := LoadImageFromStreamICM(imgData, uintptr(unsafe.Pointer(&img)))
	defer win.GlobalFree(hGlobal)
	if err != nil {
		return err
	}
	defer gdipDisposeImage.Call(img)

	return showSplashScreen(img, hwnd)
}

func showSplashScreen(gpImage uintptr, hwnd *win.HWND) error {
	arrow := uint16(win.IDC_ARROW)
	winClassName := "S1p2l3a4s5h" + strconv.Itoa(int(time.Now().Unix())) + "S1c2r3e4e5nClass" //fake 360
	wc := win.WNDCLASSEX{
		CbSize:        uint32(unsafe.Sizeof(win.WNDCLASSEX{})),
		Style:         0,
		LpfnWndProc:   syscall.NewCallback(SplashWndProc),
		HbrBackground: (win.HBRUSH)(win.COLOR_WINDOW + 1),
		HCursor:       win.LoadCursor(0, &arrow),
		HInstance:     0,
		LpszClassName: syscall.StringToUTF16Ptr(winClassName),
	}
	win.RegisterClassEx(&wc)
	defer win.UnregisterClass(syscall.StringToUTF16Ptr(winClassName))

	var width int32
	var height int32

	gdipGetImageWidth.Call(gpImage, uintptr(unsafe.Pointer(&width)))
	gdipGetImageHeight.Call(gpImage, uintptr(unsafe.Pointer(&height)))

	ptr := unsafe.Pointer(gpImage)

	var centerY = (YScreen - height) / 2
	centerY = centerY - 250
	if centerY < 10 {
		centerY = 10
	}

	*hwnd = win.CreateWindowEx(
		win.WS_EX_LAYERED|win.WS_EX_TRANSPARENT|win.WS_EX_TOPMOST|win.WS_EX_TOOLWINDOW,
		syscall.StringToUTF16Ptr(winClassName),
		syscall.StringToUTF16Ptr("S1p2l3a4s5h"+strconv.Itoa(int(time.Now().Unix()))+"S1c2r3e4e5n"),
		win.WS_POPUP,
		(XScreen-width)/2, centerY, width, height,
		0, 0, 0, ptr,
	)

	//win.SetWindowPos(hwnd, win.HWND_TOPMOST, 0, 0, 0, 0, win.SWP_FRAMECHANGED|win.SWP_NOMOVE|win.SWP_NOSIZE)
	SetLayeredWindowAttributes(
		*hwnd,
		colors.ClBlack,
		0,
		LWA_COLORKEY,
	)

	win.UpdateWindow(*hwnd)

	var msg win.MSG
	for {
		ret := win.GetMessage(&msg, *hwnd, 0, 0)
		if ret < 1 {
			//println("Splash gone")
			break
		}
		win.TranslateMessage(&msg)
		win.DispatchMessage(&msg)
	}

	return nil
}

type CREATESTRUCT struct {
	LpCreateParams uintptr
	HInstance      windows.Handle
	HMenu          windows.Handle
	HwndParent     windows.Handle
	Cy             int32
	Cx             int32
	Y              int32
	X              int32
	Style          int32
	LpszName       *uint16
	LpszClass      *uint16
	ExStyle        uint32
}

func SplashWndProc(hwnd win.HWND, msg uint32, wparam, lparam uintptr) uintptr {
	switch msg {
	case win.WM_CREATE:
		cs := (*CREATESTRUCT)(unsafe.Pointer(lparam))
		img := cs.LpCreateParams
		go func() {
			win.ShowWindow(hwnd, win.SW_SHOW)
			hdc := win.GetDC(hwnd)
			defer win.ReleaseDC(hwnd, hdc)
			var graphics uintptr
			gdipCreateFromHDC.Call(uintptr(hdc), uintptr(unsafe.Pointer(&graphics)))

			for {
				if !win.IsWindowEnabled(hwnd) {
					return
				}
				var guid GUID
				gdipImageGetFrameDimensionsList.Call(img, uintptr(unsafe.Pointer(&guid)), 1)
				var countFrame int
				gdipImageGetFrameCount.Call(img, uintptr(unsafe.Pointer(&guid)), uintptr(unsafe.Pointer(&countFrame)))

				for i := 0; i < countFrame; i++ {
					if !win.IsWindowEnabled(hwnd) {
						return
					}
					_, _, err := gdipGraphicsClear.Call(graphics, colors.ClBlack)

					if err != nil && !strings.Contains(err.Error(), "successfully") {
						return
					}
					gdipImageSelectActiveFrame.Call(img, uintptr(unsafe.Pointer(&guid)), uintptr(i))

					gdipDrawImageI.Call(graphics, img, 0, 0)
					time.Sleep(50 * time.Millisecond)
				}

			}
		}()
		break
	case win.WM_DESTROY:
		//win.DestroyWindow(0)
		//win.ShowWindow(hwnd, win.SW_SHOW)
		break
	case win.WM_CLOSE:
		win.DestroyWindow(hwnd)
		break
	default:
		return win.DefWindowProc(hwnd, msg, wparam, lparam)
	}
	return 0
}

type GUID struct {
	Data1 uint64
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type Color struct {
	A byte
	R byte
	G byte
	B byte
}
