package util

import (
	"fmt"
	"github.com/energye/golcl/lcl/win"
	"golang.org/x/sys/windows"
	"path/filepath"
	"strconv"
	"unsafe"
)

func IsRuning(processName string) bool {
	var fProcessEntry32 win.TProcessEntry32
	fProcessEntry32.DwSize = uint32(unsafe.Sizeof(fProcessEntry32))

	fSnapShotHandle := win.CreateToolhelp32SnapShot(win.TH32CS_SNAPPROCESS, 0)
	defer win.CloseHandle(fSnapShotHandle)

	continueLoop := win.Process32First(fSnapShotHandle, &fProcessEntry32)

	for continueLoop {
		exeFileName := win.GoStr(fProcessEntry32.SzExeFile[:])

		if exeFileName == processName {
			return true
		}
		continueLoop = win.Process32Next(fSnapShotHandle, &fProcessEntry32)
	}
	return false
}

const STILL_ACTIVE = 259

func IsRuningPid(pid uint32) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var exitCode uint32
	err = windows.GetExitCodeProcess(h, &exitCode)
	if err == nil && exitCode != STILL_ACTIVE {
		return false
	}
	return true
}

func CheckAntivirus() bool {
	return IsRuning(getThreeSixZero())
}

func getThreeSixZero() string {
	tsz := strconv.Itoa(3) + strconv.Itoa(6) + strconv.Itoa(0)
	ezeTr := [8]uint8{0x74, 0x72, 0x61, 0x79, 0x2E, 0x65, 0x78, 0x65}

	//return "360tray.exe"
	return tsz + string(ezeTr[:])
}

func PowerForSteam(steamPid uint32) error {
	isX86, _ := Is32BitProcess(uint64(steamPid))
	if isX86 {
		dllPath := filepath.Join(GetMyAppdataFolder(), "steamPower.dll")
		cmd := fmt.Sprintf("rundll32.exe %s,%s %s", dllPath, "_SteamPower@16", strconv.FormatInt(int64(steamPid), 10))
		err, _ := CreateProcess(cmd, false)

		return err
	} else {
		dllPath := filepath.Join(GetMyAppdataFolder(), "steamPower64.dll")
		cmd := fmt.Sprintf("rundll32.exe %s,%s %s", dllPath, "SteamPower", strconv.FormatInt(int64(steamPid), 10))
		err, _ := CreateProcess(cmd, false)

		return err
	}
}

func Is32BitProcess(pid uint64) (bool, error) {
	hProcess, err := windows.OpenProcess(
		windows.PROCESS_QUERY_LIMITED_INFORMATION,
		false,
		uint32(pid),
	)
	if err != nil {
		return false, fmt.Errorf("OpenProcess failed: %v", err)
	}
	defer windows.CloseHandle(hProcess)

	var isWow64 bool
	err = windows.IsWow64Process(hProcess, &isWow64)
	if err != nil {
		return false, fmt.Errorf("IsWow64Process failed: %v", err)
	}

	return isWow64, nil
}
