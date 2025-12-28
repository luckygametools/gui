package ui

import (
	"github.com/energye/energy/v2/cef"
	"gui/protocol"
	"gui/util"
	"strings"
)

const (
	ExeIconResId      = 2
	GamePowerGuideUrl = "https://luckygametools.github.io"
	GameHelperDll     = "GameHelper.dll"
	isDebug           = false
)

var (
	Minimized         = false
	ApplicationStatus = protocol.ApplicationStatus{
		GuiUpdate:    false,
		KitUpdate:    false,
		SteamStart:   false,
		SteamInject:  0, //0:wait 1:success 2:error
		SteamConnect: false,
		SteamLogin:   false,
	}
	BlockClose = true

	LocalPort = 443
)

func InitPort() {
	if util.IsPortTcpInUse(LocalPort) {
		processName, _ := util.GetProcessByPort(uint16(LocalPort))
		if strings.ToLower(processName) != "gamepower.exe" {
			LocalPort = util.Port()
		}
	}
}

func ExitApp() {
	BlockClose = false
	//util.CloseMutex("Game_Power_Gui")
	/*if user.GetUserData().RecoveSteamOnExit {
		os.Remove(filepath.Join(GetSteamInstallPath(), "hid.dll"))
	}*/
	// Close all windows
	for _, info := range cef.BrowserWindow.GetWindowInfos() {
		info.CloseBrowserWindow()
	}

	//systray.Quit()
}
