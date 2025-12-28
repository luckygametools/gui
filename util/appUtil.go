package util

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/lxn/win"
	"golang.org/x/sys/windows"
	"log"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	curRunDir  = ""
	curRunPath = ""
)

func IconBytesToFilePath(iconBytes []byte) (string, error) {
	bh := md5.Sum(iconBytes)
	dataHash := hex.EncodeToString(bh[:])
	iconFilePath := filepath.Join(os.TempDir(), "temp_icon_"+dataHash)

	if _, err := os.Stat(iconFilePath); os.IsNotExist(err) {
		if err := os.WriteFile(iconFilePath, iconBytes, os.ModePerm); err != nil {
			return "", err
		}
	}
	return iconFilePath, nil
}

// GetProcessPath Obtain the path of the process based on PID
func GetProcessPath(pid uint32) (string, error) {
	hProcess, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(hProcess)

	var buffer [windows.MAX_PATH]uint16
	size := uint32(len(buffer))
	err = windows.QueryFullProcessImageName(hProcess, 0, &buffer[0], &size)
	if err != nil {
		return "", err
	}

	return syscall.UTF16ToString(buffer[:]), nil
}

// CreateProcess Create a process with a console
func CreateProcess(command string, newGroup bool) (error, uint32) {
	//cmd := "cmd.exe"
	//args := []string{"/C", command}
	//
	cmdLine, err := windows.UTF16PtrFromString(command)
	if err != nil {
		return fmt.Errorf("error converting command line: %v", err), 0
	}

	var si windows.StartupInfo
	var pi windows.ProcessInformation

	var sa windows.SecurityAttributes
	sa.Length = uint32(unsafe.Sizeof(sa))
	sa.InheritHandle = 1

	creationFlags := windows.CREATE_NEW_CONSOLE
	if newGroup {
		creationFlags = creationFlags | windows.CREATE_NEW_PROCESS_GROUP
	}
	err = windows.CreateProcess(
		nil,                   // lpApplicationName
		cmdLine,               // lpCommandLine
		&sa,                   // lpProcessAttributes
		nil,                   // lpThreadAttributes
		true,                  // bInheritHandles
		uint32(creationFlags), // dwCreationFlags
		nil,                   // lpEnvironment
		nil,                   // lpCurrentDirectory
		&si,                   // lpStartupInfo
		&pi,                   // lpProcessInformation
	)
	if err != nil {
		return fmt.Errorf("error creating process: %v", err), 0
	}

	defer windows.CloseHandle(pi.Process)
	defer windows.CloseHandle(pi.Thread)

	return nil, pi.ProcessId
}

func CreateMutex(name string, initOwner bool) (windows.Handle, error) {
	mutexName, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}

	handle, err := windows.CreateMutex(nil, initOwner, mutexName)
	if err != nil {
		return 0, err
	}

	return handle, nil
}

func CloseMutex(name string) {
	mutexName, _ := windows.UTF16PtrFromString(name)

	handle, err := windows.OpenMutex(windows.SYNCHRONIZE, false, mutexName)
	if err != nil {
		log.Printf("[Error]:OpenMutex %s failed: %v\n", name, err)
		return
	}

	defer windows.CloseHandle(handle)
	err = windows.ReleaseMutex(handle)
	if err != nil {
		fmt.Printf("[Error]:ReleaseMutex %s failed: %v\n", name, err)
		return
	}
}

func GetMyAppdataFolder() string {
	appDataPath := os.Getenv("APPDATA")
	if appDataPath == "" {
		log.Println("Error: APPDATA environment variable not set and default ./")
		appDataPath = "./"
	}

	myAppDataPath := filepath.Join(appDataPath, "luckygametools")
	err := os.MkdirAll(myAppDataPath, os.ModePerm)
	if err != nil {
		log.Println("Error creating directory luckygametools:", err)
	}
	return myAppDataPath
}

/*
*
Retrieve the directory where the current exe is running
*/
func GetCurRunDir() string {
	if curRunDir == "" {
		curRunDir = filepath.Dir(GetCurRunPath())
	}
	return curRunDir
}

/*
*
Get the current exe running path
*/
func GetCurRunPath() string {
	if curRunPath == "" {
		executablePath, err := os.Executable()
		if err != nil {
			log.Printf(" os.Executable error:", err)
			return ""
		}

		absolutePath, _ := filepath.Abs(executablePath)
		if err != nil {
			log.Printf("filepath.Abs error:", err)
			return ""
		}

		realPath, err := filepath.EvalSymlinks(absolutePath)
		if err != nil {
			log.Printf("filepath.EvalSymlinks error:", err)
			return ""
		}
		curRunPath = realPath
	}

	return curRunPath
}

func FileExists(filename string) bool {
	_, err := os.Stat(filename)
	return !os.IsNotExist(err)
}

func GetExeResource(resId uint) ([]byte, error) {
	hModule := win.HMODULE(win.GetModuleHandle(nil))
	if hModule == win.HMODULE(0) {
		return nil, lastError("GetModuleHandle")
	}

	hres := win.FindResource(hModule, win.MAKEINTRESOURCE(uintptr(resId)), win.MAKEINTRESOURCE(uintptr(resId)) /*RT_FONT*/)
	if hres == win.HRSRC(0) {
		return nil, lastError("FindResource")
	}

	size := win.SizeofResource(hModule, hres)
	if size == 0 {
		return nil, lastError("SizeofResource")
	}

	hResLoad := win.LoadResource(hModule, hres)
	if hResLoad == win.HGLOBAL(0) {
		return nil, lastError("LoadResource")
	}

	hResDataPointer := win.LockResource(hResLoad)
	if hResDataPointer == 0 {
		return nil, lastError("LockResource")
	}

	// Convert the resource data to a byte slice
	iconBytes := make([]byte, size)

	// Copy the data from the pointer to the byte slice
	copy(iconBytes, (*[1 << 30]byte)(unsafe.Pointer(hResDataPointer))[:size:size])

	return iconBytes, nil
}

/*func PlayGif(imageView *walk.ImageView, imgPath string) {
	file, err := os.Open(imgPath)
	if err != nil {
		log.Printf("[Error]:read img fail path:%s \r\n", imgPath, err)
		return
	}
	defer file.Close()

	gifImage, err := gif.DecodeAll(file)
	if err != nil {
		panic(err)
	}
	// 显示GIF
	go func() {
		for {

			for _, frame := range gifImage.Image {
				img, _ := walk.NewBitmapFromImage(frame)
				imageView.SetImage(img)
				time.Sleep(time.Duration(gifImage.Delay[0]) * 5 * time.Millisecond)
			}
		}

	}()
}*/

func SetProcessDPIAware() (uintptr, error) {
	ret, _, err := setProcessDPIAware.Call()
	return ret, err
}

func GetClassName(hwnd win.HWND) (string, error) {
	buf := make([]uint16, 256)
	_, err := win.GetClassName(hwnd, &buf[0], len(buf))
	if err != nil {
		return "", err
	}
	className := win.UTF16PtrToString(&buf[0])

	return className, nil
}

func GetChildHandleByClassName(hwnd win.HWND, classNameArg string) win.HWND {
	childHwnd := win.GetWindow(hwnd, win.GW_CHILD)
	for {
		childHwnd = win.GetWindow(childHwnd, win.GW_HWNDNEXT)
		if childHwnd == 0 {
			log.Println("[Warn]: GetChildHandleByClassName not found ", classNameArg)
			break
		}
		className, err := GetClassName(childHwnd)
		if err != nil {
			log.Println("[Error]: GetChildHandleByClassName GetClassName", classNameArg, err)
			break
		}
		if className == classNameArg {
			return childHwnd
		}
	}

	return 0
	/**
	win.EnumChildWindows(mainHwnd, syscall.NewCallback(func(hwnd win.HWND, lParam uintptr) uintptr {
		buf := make([]uint16, 256)
		win.GetClassName(hwnd, &buf[0], len(buf))
		className := win.UTF16PtrToString(&buf[0])

		if className == "webview_widget" {
			mainWebViewRealHand = hwnd
			win.ShowWindow(mainWebViewRealHand, win.SW_SHOWMAXIMIZED)
			//0 stop Enum Child
			return 0
		}
		return 1
	}), 0)
	*/
}

func lastError(win32FuncName string) error {
	if errno := win.GetLastError(); errno != win.ERROR_SUCCESS {
		return errors.New(fmt.Sprintf("%s: Error %d", win32FuncName, errno))
	}

	return errors.New(win32FuncName)
}

func Xor(message []byte, keywords []byte) []byte {
	messageLen := len(message)
	keywordsLen := len(keywords)

	result := make([]byte, messageLen)

	for i := 0; i < messageLen; i++ {
		result[i] = message[i] ^ keywords[i%keywordsLen]
	}
	return result
}

func RecoverKitExe() {
	gamePowerExePath := filepath.Join(GetCurRunDir(), "GamePower.exe")

	gamePowerExeBakPath := filepath.Join(GetMyAppdataFolder(), "GamePower.exe.bak")
	if FileExists(gamePowerExeBakPath) {
		var err error
		gamePowerNewData, err := os.ReadFile(gamePowerExeBakPath)
		if err == nil && len(gamePowerNewData) > 1024*1024 {
			//LuckyGameT00ls
			xorKey := [14]uint8{0x4C, 0x75, 0x63, 0x6B, 0x79, 0x47, 0x61, 0x6D, 0x65, 0x54, 0x30, 0x30, 0x6C, 0x73}
			gamePowerNewData = Xor(gamePowerNewData, []byte(string(xorKey[:])+GetHostName()))
			RandomPEData(&gamePowerNewData)
			err := os.WriteFile(gamePowerExePath, gamePowerNewData, os.ModePerm)
			if err == nil {
				return
			} else {
				log.Println("[ERROR]: recoverKitExe GamePower.exe.bak fail", err)
			}
		} else {
			log.Println("[ERROR]:  Read GamePower.exe.bak fail", err)
		}
	}

	if FileExists(gamePowerExePath) {
		gamePowerNewData, err := os.ReadFile(gamePowerExePath)
		if err == nil && len(gamePowerNewData) > 1024*1024 {
			RandomPEData(&gamePowerNewData)
			err = os.WriteFile(gamePowerExePath, gamePowerNewData, os.ModePerm)
			if err == nil {
				return
			} else {
				log.Println("[ERROR]: recoverKitExe  GamePower.exe fail", err)
			}
		} else {
			log.Println("[ERROR]:  Read GamePower.exe fail", err)
		}
	}

	gamePowerTmpExePath := filepath.Join(GetMyAppdataFolder(), "GamePower.tmp.exe")

	if FileExists(gamePowerTmpExePath) {
		gamePowerNewData, err := os.ReadFile(gamePowerTmpExePath)
		if err == nil && len(gamePowerNewData) > 1024*1024 {
			RandomPEData(&gamePowerNewData)
			err = os.WriteFile(gamePowerExePath, gamePowerNewData, os.ModePerm)
			if err == nil {
				return
			} else {
				log.Println("[ERROR]: recoverKitExe  GamePower.tmp.exe fail", err)
			}
		} else {
			log.Println("[ERROR]:  ReadGamePower.tmp.exe fail", err)
		}
	}

	log.Println("[ERROR]: recoverKitExe fail !!!")
}
