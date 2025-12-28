package util

/*
#cgo LDFLAGS: -lole32 -lshell32
#include <windows.h>
#include <shlobj.h>
#include <objbase.h>

void OpenFolderAndSelectItem(const char *path) {
    CoInitialize(NULL);

    LPITEMIDLIST pidl = ILCreateFromPathA(path);
    if (pidl) {
        SHOpenFolderAndSelectItems(pidl, 0, NULL, 0);
        ILFree(pidl);
    }

    CoUninitialize();
}
*/
import "C"
import (
	"encoding/binary"
	"errors"
	"fmt"
	"github.com/energye/energy/v2/examples/common"
	"github.com/lxn/win"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var (
	XScreen = win.GetSystemMetrics(win.SM_CXSCREEN)
	YScreen = win.GetSystemMetrics(win.SM_CYSCREEN)

	user32     = windows.NewLazySystemDLL("user32.dll")
	kernel32   = syscall.NewLazyDLL("kernel32.dll")
	iphlpapi   = syscall.NewLazyDLL("iphlpapi.dll")
	modVersion = syscall.NewLazyDLL("version.dll")

	procGetFileVersionInfoSize = modVersion.NewProc("GetFileVersionInfoSizeW")
	procGetFileVersionInfo     = modVersion.NewProc("GetFileVersionInfoW")
	procVerQueryValue          = modVersion.NewProc("VerQueryValueW")
	getUserDefaultUILanguage   = kernel32.NewProc("GetUserDefaultUILanguage")
	getLocaleInfoW             = kernel32.NewProc("GetLocaleInfoW")
	setLayeredWindowAttributes = user32.NewProc("SetLayeredWindowAttributes")
	setProcessDPIAware         = user32.NewProc("SetProcessDPIAware")
	getWindowDC                = user32.NewProc("GetWindowDC")
	createSolidBrush           = gdi32.NewProc("CreateSolidBrush")
	fillRect                   = user32.NewProc("FillRect")
	procGetExtendedTcpTable    = iphlpapi.NewProc("GetExtendedTcpTable")
	getForegroundWindow        = user32.NewProc("GetForegroundWindow")
	procGetComputerNameW       = kernel32.NewProc("GetComputerNameW")
)

const (
	TCP_TABLE_OWNER_PID_ALL = 5
)

type MIB_TCPROW_OWNER_PID struct {
	dwState      uint32
	dwLocalAddr  uint32
	dwLocalPort  uint32
	dwRemoteAddr uint32
	dwRemotePort uint32
	dwOwningPid  uint32
}

type MIB_TCPTABLE_OWNER_PID struct {
	dwNumEntries uint32
	table        [1]MIB_TCPROW_OWNER_PID
}

// Htons converts a uint16 from host-to-network byte order.
func Htons(port uint16) uint16 {
	return (port<<8)&0xff00 | port>>8
}

func GetLocale() string {

	langID, _, _ := getUserDefaultUILanguage.Call()
	// Get the address of GetLocaleInfoW

	// Buffer for the language name
	buf := make([]uint16, 256)

	// LOCALE_SENGLISHLANGUAGENAME is 0x1001
	ret, _, err := getLocaleInfoW.Call(
		langID,
		0x1001, // LOCALE_SENGLISHLANGUAGENAME
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)

	if ret == 0 {
		log.Println("Error getting language name:", err)
		return ""
	}

	// Convert UTF-16 to string
	languageName := utf16.Decode(buf[:ret-1]) // -1 to remove the trailing null character
	log.Printf("Current UI Language Name: %s\n", string(languageName))
	return string(languageName)
}

func IsWindows10OrAbove() bool {
	type OSVERSIONINFOEX struct {
		dwOSVersionInfoSize uint32
		dwMajorVersion      uint32
		dwMinorVersion      uint32
		dwBuildNumber       uint32
		dwPlatformId        uint32
		szCSDVersion        [128]uint16
		wServicePackMajor   uint16
		wServicePackMinor   uint16
		wSuiteMask          uint16
		wProductType        uint8
	}

	var osvi OSVERSIONINFOEX
	osvi.dwOSVersionInfoSize = uint32(unsafe.Sizeof(osvi))

	ret, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetVersionExW").Call(uintptr(unsafe.Pointer(&osvi)))
	if ret == 0 {
		log.Println("Unknow Windows version")
		return false
	}

	//Determine whether it is Windows 10 or higher version
	isWindows10OrAbove := (osvi.dwMajorVersion > 10) || (osvi.dwMajorVersion == 10 && osvi.dwMinorVersion >= 0)

	if isWindows10OrAbove {
		log.Println("Windows version :", osvi.dwMajorVersion)
		return true
	} else {
		log.Println("Windows version :", osvi.dwMajorVersion)
		return false
	}
}

func IsForegroundWindow(hwnd win.HWND) bool {
	ret, _, _ := getForegroundWindow.Call()
	return win.HWND(ret) == hwnd
}

func OpenUrl(url string, force bool) bool {
	if !force {
		if CheckAntivirus() && strings.HasPrefix(url, "steam://") && !IsRuning("steam.exe") {
			return false
		}
	}

	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	err := cmd.Start()
	if err != nil {
		log.Printf("[Error]:open url: %s %v\r\n", url, err)
	}
	return true
}

func IsAdmin() bool {
	var sid *windows.SID
	err := windows.AllocateAndInitializeSid(&windows.SECURITY_NT_AUTHORITY, 2,
		windows.SECURITY_BUILTIN_DOMAIN_RID, windows.DOMAIN_ALIAS_RID_ADMINS,
		0, 0, 0, 0, 0, 0, &sid)
	if err != nil {
		return false
	}
	defer windows.FreeSid(sid)

	token := windows.Token(0)
	isMember, err := token.IsMember(sid)
	if err != nil {
		return false
	}
	return isMember
}

func OpenFolderAndSelectItem(filePath string) error {
	filePath = strings.ReplaceAll(filePath, "/", "\\")

	cOldFilePath := C.CString(filePath)
	defer C.free(unsafe.Pointer(cOldFilePath))
	C.OpenFolderAndSelectItem(cOldFilePath)
	if err := C.GetLastError(); err != 0 {
		log.Printf("[Error]: Failed to open folder and select item: %v \r\n", err)
		return errors.New("failed to open folder and select item")
	}
	return nil
}

func IsPortTcpInUse(port int) bool {
	//Check all network interfaces
	allInterfaces := []string{"127.0.0.1", "[::1]", "", "0.0.0.0"} // IPv4 和 IPv6 地址
	for _, iface := range allInterfaces {
		address := fmt.Sprintf("%s:%d", iface, port)
		listener, err := net.Listen("tcp", address)
		if err != nil || listener == nil {
			// If any interface binding fails, it means the port is already occupied
			log.Printf("[Warn]addr:%s  bind  err:%v", address, err)
			return true
		}
		if listener != nil {
			listener.Close()
		}
	}
	return false
	//return isPortInUseOnAllInterfaces(port)
}

func isPortInUseOnAllInterfaces(port int) bool {
	interfaces, err := net.Interfaces()
	if err != nil {
		return false
	}

	for _, iface := range interfaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ip, _, err := net.ParseCIDR(addr.String())
			if err != nil {
				continue
			}
			ipstr := ip.String()
			if strings.Contains(ipstr, ":") {
				ipstr = "[" + ipstr + "]"
			}
			address := fmt.Sprintf("%s:%d", ipstr, port)
			listener, err := net.Listen("tcp", address)
			if err != nil || listener == nil {
				// If the listening fails, it means that this address and port are occupied
				log.Printf("[Warn]addr:%s  iface name:%s bind  err:%v", address, iface.Name, err)
				return true
			}
			if listener != nil {
				listener.Close()
			}
		}
	}
	return false
}

func GetPidByPort(port uint16) uint32 {
	var size uint32
	procGetExtendedTcpTable.Call(0, uintptr(unsafe.Pointer(&size)), 0, 2, TCP_TABLE_OWNER_PID_ALL, 0)

	buf := make([]byte, size)
	ret, _, err := procGetExtendedTcpTable.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 0, 2, TCP_TABLE_OWNER_PID_ALL, 0)
	if ret != 0 {
		log.Printf("[Error]: calling GetExtendedTcpTable: %d \r\n", ret, err)
		return 0
	}

	table := (*MIB_TCPTABLE_OWNER_PID)(unsafe.Pointer(&buf[0]))
	nPort := Htons(port)
	for i := 0; i < int(table.dwNumEntries); i++ {
		row := (*MIB_TCPROW_OWNER_PID)(unsafe.Pointer(uintptr(unsafe.Pointer(&table.table[0])) + uintptr(i)*unsafe.Sizeof(table.table[0])))
		if row.dwLocalPort == uint32(nPort) {
			log.Printf("[Info]: Port %d is being used by process with PID %d\r\n", port, row.dwOwningPid)
			return row.dwOwningPid
		}
	}

	return 0
}

func GetProcessByPort(port uint16) (string, uint32) {
	pid := GetPidByPort(port)
	if pid == 0 {
		return "", pid
	}
	path, err := GetProcessPath(pid)
	if err != nil {
		log.Printf("[Warn]: GetProcessPath with pid:%d port: %d %v\r\n", pid, port, err)
		return "", pid
	}

	return filepath.Base(path), pid
}

// CenterWindow Display the window in the center
func CenterWindow(w win.HWND, width, height int) {
	var centerY = (YScreen - int32(height)) / 2
	centerY = centerY - 250
	if centerY < 10 {
		centerY = 10
	}
	var centerX = (XScreen - int32(width)) / 2
	win.SetWindowPos(
		w,
		win.HWND_TOP,
		centerX,
		centerY,
		int32(width),
		int32(height),
		win.SWP_FRAMECHANGED,
	)
}

func WindowSizeWithParent(parent, child win.HWND) {
	var rect win.RECT
	win.GetClientRect(parent, &rect)
	var height = rect.Bottom - rect.Top
	var width = rect.Right - rect.Left
	win.SetWindowPos(child, win.HWND_TOP, rect.Left, rect.Top, width, height, win.SWP_NOMOVE|win.SWP_NOZORDER|win.SWP_FRAMECHANGED)
}

type NCCALCSIZE_PARAMS struct {
	Rgrc  [3]win.RECT
	LpPos uintptr
}

func WindowNoBorder(hwnd win.HWND) {
	const borderWidth = 1
	var originalWndProc uintptr
	newWndProc := syscall.NewCallback(func(hwndArg win.HWND, msg uint32, wParam, lParam uintptr) uintptr {
		switch msg {
		//https://learn.microsoft.com/zh-cn/windows/win32/winmsg/wm-nccalcsize?redirectedfrom=MSDN
		case win.WM_NCCALCSIZE:
			if wParam == 1 {
				nccsp := (*NCCALCSIZE_PARAMS)(unsafe.Pointer(lParam))
				nccsp.Rgrc[0].Left += borderWidth + 5
				nccsp.Rgrc[0].Right -= borderWidth + 5
				//nccsp.Rgrc[0].Top += borderWidth  There are white bars
				nccsp.Rgrc[0].Bottom -= borderWidth + 5
				return 0
			}
		case win.WM_NCPAINT:
			{
				hdc, _, _ := getWindowDC.Call(uintptr(hwndArg))
				defer win.ReleaseDC(hwndArg, win.HDC(hdc))

				var rect win.RECT
				win.GetWindowRect(hwndArg, &rect)
				// Adjust RECT coordinates relative to client area of the window
				rect.Top -= 10000
				rect.Left -= 10000

				brush, _, _ := createSolidBrush.Call(uintptr(win.RGB(0, 0, 0)))
				defer win.DeleteObject(win.HGDIOBJ(brush))

				fillRect.Call(hdc, uintptr(unsafe.Pointer(&rect)), brush)

				return 0
			}
		case win.WM_ERASEBKGND:
			return 1 // Prevent background erasure and reduce flicker
		case win.WM_SIZE:
			win.InvalidateRect(hwndArg, nil, true)
			return 0
		}
		return win.CallWindowProc(originalWndProc, hwndArg, msg, wParam, lParam)
	})
	originalWndProc = win.SetWindowLongPtr(hwnd, win.GWLP_WNDPROC, newWndProc)

	//|win.WS_THICKFRAME
	win.SetWindowLong(hwnd, win.GWL_STYLE, win.GetWindowLong(hwnd, win.GWL_STYLE)&^(win.WS_CAPTION|win.WS_MAXIMIZE|win.WS_MINIMIZE|win.WS_ICONIC|win.WS_VSCROLL|win.WS_BORDER|win.WS_SYSMENU|win.WS_TABSTOP))
	//win.SetWindowLong(hwnd, win.GWL_EXSTYLE, win.GetWindowLong(hwnd, win.GWL_EXSTYLE)|win.WS_EX_PALETTEWINDOW&^win.WS_EX_WINDOWEDGE)
	win.SetWindowPos(hwnd, win.HWND_TOP, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE|win.SWP_NOZORDER|win.SWP_FRAMECHANGED)

}

const (
	LWA_COLORKEY = 0x00000001
	LWA_ALPHA    = 0x00000002
)

/*
*
must win.GWL_EXSTYLE) | win.WS_EX_LAYERED
*/
func SetLayeredWindowAttributes(hwnd win.HWND, crKey uint32, bAlpha byte, dwFlags uint32) (bool, error) {
	win.SetWindowLong(hwnd, win.GWL_EXSTYLE, win.GetWindowLong(hwnd, win.GWL_EXSTYLE)|win.WS_EX_LAYERED)

	ret, _, err := setLayeredWindowAttributes.Call(
		uintptr(hwnd),
		uintptr(crKey),
		uintptr(bAlpha),
		uintptr(dwFlags),
	)
	return ret != 0, err
}

// WindowMaximizeWithoutCoveringTaskbar maximizes the window without covering the taskbar.
func WindowMaximizeWithoutCoveringTaskbar(hwnd win.HWND) {
	win.ShowWindow(hwnd, win.SW_MAXIMIZE)
	// Get the screen dimensions excluding the taskbar.
	var mi win.MONITORINFO
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	monitor := win.MonitorFromWindow(hwnd, win.MONITOR_DEFAULTTONEAREST)
	win.GetMonitorInfo(monitor, &mi)

	// Set the window position and size.
	win.SetWindowPos(hwnd, win.HWND_TOP,
		mi.RcWork.Left, mi.RcWork.Top,
		mi.RcWork.Right-mi.RcWork.Left, mi.RcWork.Bottom-mi.RcWork.Top,
		win.SWP_FRAMECHANGED|win.SWP_NOOWNERZORDER)
}

func WindowTop(w win.HWND) {
	win.ShowWindow(w, win.SW_SHOWNORMAL)

	win.SetWindowPos(w, win.HWND_TOPMOST, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE)
	win.SetWindowPos(w, win.HWND_NOTOPMOST, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE)
}

func WindowDisableChangeSize(w win.HWND) {
	defaultStyle := win.GetWindowLong(w, win.GWL_STYLE) // Gets current style
	newStyle := defaultStyle &^ win.WS_THICKFRAME       // Remove WS_THICKFRAME
	win.SetWindowLong(w, win.GWL_STYLE, newStyle)
}

func AutoStart(appName string, isCancel bool) error {
	exePath := GetCurRunPath()

	key, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()

	if isCancel {
		DeleteStartupTask(appName)
		err = key.DeleteValue(appName)
		if err != nil {
			return err
		}
	} else {
		CreateStartupTask(appName, true)
		err = key.SetStringValue(appName, exePath)
		if err != nil {
			return err
		}
	}

	return nil
}

func CreateStartupTask(taskName string, requireAdmin bool) error {
	// 獲取完整路徑
	absPath := GetCurRunPath()
	// 基本參數
	args := []string{"/create", "/tn", taskName, "/tr", absPath, "/sc", "onlogon", "/f"}

	// 設置權限級別
	if requireAdmin {
		// 以最高權限運行（管理員權限）
		args = append(args, "/rl", "highest")
	} else {
		// 以當前用戶權限運行
		args = append(args, "/rl", "limited")
	}

	// 可選：添加用戶賬戶信息（如果需要指定用戶）
	// args = append(args, "/ru", "SYSTEM")  // 以SYSTEM賬戶運行
	// 或者
	// args = append(args, "/ru", "USERNAME", "/rp", "PASSWORD")  // 以特定用戶運行

	cmd := exec.Command("schtasks", args...)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("[error]:CreateStartupTask: %s, %w", output, err)
	}

	log.Println("[info]:CreateStartupTask:", taskName)
	return nil
}

func DeleteStartupTask(taskName string) error {
	cmd := exec.Command("schtasks", "/delete", "/tn", taskName, "/f")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("[error]:DeleteStartupTask: %s, %w", output, err)
	}

	log.Println("[info]:DeleteStartupTask:", taskName)
	return nil
}

func CopyFile(srcFile, dstFile string) error {
	source, err := os.Open(srcFile)
	if err != nil {
		log.Printf("[Error]:Failed to open source file %s: %v \n", srcFile, err)
		return err
	}
	defer source.Close()

	destination, err := os.OpenFile(dstFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.ModePerm)
	if err != nil {
		log.Printf("[Error]:Failed to open destination file %s: %v \n", dstFile, err)
		return err
	}
	defer destination.Close()

	_, err = io.Copy(destination, source)
	if err != nil {
		log.Printf("[Error]:Failed to copy %s -> %s : %v \n", srcFile, dstFile, err)
		return err
	}
	return nil
}

func RandomPEData(peData *[]byte) {
	// 獲取當前時間戳
	timestamp := time.Now().UnixNano()
	timeBytes := make([]byte, 8)
	binary.LittleEndian.PutUint64(timeBytes, uint64(timestamp))

	// 獲取進程ID
	pid := os.Getpid()
	pidBytes := make([]byte, 4)
	binary.LittleEndian.PutUint32(pidBytes, uint32(pid))

	// 通過指針修改原始切片
	*peData = append(*peData, timeBytes...)
	*peData = append(*peData, []byte("lgt")...)
	*peData = append(*peData, pidBytes...)
}

func GetHostName() string {
	// os.Hostname
	nSize := uint32(256)
	buf := make([]uint16, nSize)

	// 调用函数
	ret, _, err := procGetComputerNameW.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&nSize)))
	if ret == 0 {
		log.Printf("Error getting computer name: %v\n", err)
		return "steamyyds"
	}

	hostname := syscall.UTF16ToString(buf)

	return hostname
}

func PortInRange(min, max int) (int, error) {
	for port := min; port <= max; port++ {
		addr := fmt.Sprintf("127.0.0.1:%d", port)
		ln, err := net.Listen("tcp", addr)
		if err == nil {
			ln.Close() // 立即释放
			return port, nil
		}
	}
	return 0, fmt.Errorf("no free port in range %d-%d", min, max)
}

func Port() int {
	port, err := PortInRange(10086, 10101)
	if err != nil {
		log.Printf("Error getting Use Port: %v \n", err)

		return common.Port()
	}
	return port
}

// VS∝XEDFILEINFO structure (used to obtain numerical version numbers, such as 1.0.0.0)
type VS_FIXEDFILEINFO struct {
	Signature        uint32
	StrucVersion     uint32
	FileVersionMS    uint32
	FileVersionLS    uint32
	ProductVersionMS uint32
	ProductVersionLS uint32
	FileFlagsMask    uint32
	FileFlags        uint32
	FileOS           uint32
	FileType         uint32
	FileSubtype      uint32
	FileDateMS       uint32
	FileDateLS       uint32
}

func GetFileVersion() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", err
	}

	ptr := func(val interface{}) uintptr {
		switch v := val.(type) {
		case string:
			return uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(v)))
		case []byte:
			return uintptr(unsafe.Pointer(&v[0]))
		default:
			return 0
		}
	}

	var handle uintptr
	size, _, _ := procGetFileVersionInfoSize.Call(
		ptr(exePath),
		uintptr(unsafe.Pointer(&handle)),
	)
	if size == 0 {
		return "", fmt.Errorf("no version info found (did you embed resource?)")
	}

	infoData := make([]byte, size)
	ret, _, _ := procGetFileVersionInfo.Call(
		ptr(exePath),
		handle,
		size,
		ptr(infoData),
	)
	if ret == 0 {
		return "", fmt.Errorf("failed to read version info")
	}

	var vptr uintptr
	var vlen uint32
	ret, _, _ = procVerQueryValue.Call(
		ptr(infoData),
		ptr(`\VarFileInfo\Translation`),
		uintptr(unsafe.Pointer(&vptr)),
		uintptr(unsafe.Pointer(&vlen)),
	)

	if ret != 0 && vlen >= 4 {
		verTranslation := make([]byte, 4)
		for i := uint32(0); i < vlen; i++ {
			verTranslation[i] = *(*byte)(unsafe.Pointer(vptr + uintptr(i)))
		}

		langID := binary.LittleEndian.Uint16(verTranslation[0:2])
		charsetID := binary.LittleEndian.Uint16(verTranslation[2:4])

		subBlock := fmt.Sprintf("\\StringFileInfo\\%04x%04x\\ProductVersion", langID, charsetID)

		ret, _, _ = procVerQueryValue.Call(
			ptr(infoData),
			ptr(subBlock),
			uintptr(unsafe.Pointer(&vptr)),
			uintptr(unsafe.Pointer(&vlen)),
		)

		if ret != 0 {
			return utf16PtrToString(vptr), nil
		}
	}

	return "", fmt.Errorf("version string not found")
}

// Assist: Read strings from uintptr (UTF-16 char *)
func utf16PtrToString(ptr uintptr) string {
	if ptr == 0 {
		return ""
	}
	var us []uint16
	for i := 0; i < 1024; i++ {
		u := *(*uint16)(unsafe.Pointer(ptr + uintptr(i*2)))
		if u == 0 {
			break
		}
		us = append(us, u)
	}
	return syscall.UTF16ToString(us)
}
