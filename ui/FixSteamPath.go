package ui

import (
	"github.com/energye/golcl/lcl"
	"github.com/lxn/win"
	"golang.org/x/sys/windows/registry"
	"gui/protocol"
	"gui/user"
	"gui/util"
	"log"
	"path/filepath"
	"time"
)

func RunSteamCMD(cmd string, fakeName bool) {
	//判斷steam進程是否正在遠行，是的話提示進程殺死
	nowSteamPid := GetNowSteamPid()
	if nowSteamPid != 0 && util.IsRuningPid(uint32(nowSteamPid)) || util.IsRuning("steam.exe") || util.IsRuning("steam-lucky.exe") {
		NofityAlertMsg(Text("Steam is Running,Please Exist Steam(You can also exit from the task manager)"), 3000)
		return
	}

	go func() {
		steamExePath := filepath.Join(GetSteamInstallPath(), "steam.exe")
		fakeSteamExePath := filepath.Join(GetSteamInstallPath(), "steam-lucky.exe")
		if util.FileExists(steamExePath) {
			util.CopyFile(steamExePath, fakeSteamExePath)
		}
		var err error
		var steamPid = uint32(0)
		cmd += " -noverifyfiles  -nodircheck -nobootstrapperupdate -skipinitialbootstrap"
		if fakeName && util.FileExists(fakeSteamExePath) {
			err, steamPid = util.CreateProcess(fakeSteamExePath+" "+cmd, true)
		} else {
			err, steamPid = util.CreateProcess(steamExePath+" "+cmd, true)
		}

		if err != nil {
			log.Println("[ERROR]: start run steam.exe ", err)
			time.Sleep(time.Second * 2)
			if !NofityAlertMsg(Text("Run steam.exe Error:")+err.Error(), 20000) {
				go lcl.Application.MessageBox(Text("Run steam.exe Error:")+err.Error(), Text("Error"), win.MB_ICONERROR|win.MB_TOPMOST)
			}
		} else {
			if user.GetUserData().SteamPowerMode == string(protocol.ESteamPowerMode_PURE) {
				//注入steam sleep一會兒，不然內存加截會抵賬
				dllPath := filepath.Join(util.GetMyAppdataFolder(), "steamPower.dll")
				if !util.FileExists(dllPath) {
					changeSteamPowerMode(string(protocol.ESteamPowerMode_PURE))
				}
				time.Sleep(time.Millisecond * 150)
				err = util.PowerForSteam(steamPid)
				if err != nil {
					changeSteamPowerMode(string(protocol.ESteamPowerMode_PURE))
					time.Sleep(time.Millisecond * 150)

					err = util.PowerForSteam(steamPid)
					if err != nil {
						if !NofityAlertMsg(Text("Power For steam Error:")+err.Error(), 20000) {
							go lcl.Application.MessageBox(Text("Power For steam Error:")+err.Error(), Text("Error"), win.MB_ICONERROR|win.MB_TOPMOST)
						}
					}
				}
			}

		}
	}()

}

func GetNowSteamPid() uint64 {
	key, err := registry.OpenKey(registry.CURRENT_USER, `SOFTWARE\Valve\Steam\ActiveProcess`, registry.READ)
	if err != nil {
		log.Printf("[Error]: opening key:%s  %v\r\n", `HKEY_CURRENT_USER\SOFTWARE\Valve\Steam\ActiveProcess`, err)
		return 0
	}
	defer key.Close()

	pid, _, err := key.GetIntegerValue("pid")
	if err != nil {
		log.Printf("[Error]: Regedit reading value:pid  %v \n", err)
		return 0
	}

	return pid
}
