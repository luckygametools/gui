package ui

import (
	"github.com/energye/energy/v2/cef"
	"github.com/energye/energy/v2/cef/ipc"
	"gui/protocol"
	"gui/user"
	"strconv"
	"strings"
)

func NofityKitNetOK() {
	ipc.Emit("kitNetOK")
}

func NofityVideoMuted(isTrunOnVideoSound bool) {
	if cef.BrowserWindow == nil {
		return
	}
	chromium := cef.BrowserWindow.MainWindow().Chromium()
	if chromium == nil {
		return
	}
	chromium.ExecuteJavaScript(`
		 isTrunOnVideoSound=`+strconv.FormatBool(isTrunOnVideoSound)+`;
		 var videos = document.querySelectorAll('video');
		  videos.forEach(function(video) {
			video.muted = `+strconv.FormatBool(!isTrunOnVideoSound)+`;
		  });`, "", 0)
}

func NofityFocusApp(isFocus bool) {
	if cef.BrowserWindow == nil {
		return
	}
	chromium := cef.BrowserWindow.MainWindow().Chromium()
	if chromium == nil {
		return
	}
	chromium.ExecuteJavaScript("focusApp="+strconv.FormatBool(isFocus), "", 0)
}

func NofityNewSysAd() {
	ipc.Emit("newSysAd", user.GetUserData().SysAd)
}

func NofityMsg(response protocol.NotifyMsg) {
	if response.Position == "notification" {
		if response.Level == 1 {
			NofityShowMsg(Text(response.Msg), int(response.Duration))
		} else if response.Level == 2 {
			NofityAlertMsg(Text(response.Msg), int(response.Duration))
		}
	}
}

func NofityShowMsg(msg string, durationMS int) {
	if cef.BrowserWindow == nil {
		return
	}
	chromium := cef.BrowserWindow.MainWindow().Chromium()
	if chromium == nil {
		return
	}
	chromium.ExecuteJavaScript("showMsg('"+msg+"',"+strconv.Itoa(durationMS)+")", "", 0)
}

func NofityAlertMsg(msg string, durationMS int) bool {
	if cef.BrowserWindow == nil {
		return false
	}
	if cef.BrowserWindow.MainWindow() == nil {
		return false
	}
	chromium := cef.BrowserWindow.MainWindow().Chromium()
	if chromium == nil {
		return false
	}
	chromium.ExecuteJavaScript("alertMsg('"+msg+"',"+strconv.Itoa(durationMS)+")", "", 0)

	return true
}
func NofityApplicationStatusUpdate() {
	if ApplicationStatus.SteamConnect && (1 != ApplicationStatus.SteamInject) {
		NofityAlertMsg(Text("If it affects game downloads, please turn off the network firewall!"), 5000)
	}
	ipc.Emit("applicationStatusUpdate", ApplicationStatus)
	go func() {
		if ApplicationStatus.GuiUpdate || ApplicationStatus.KitUpdate {
			//Do not send messages again in the receiving thread, asynchronous is required
			appVersion := GetApplicationVersion()

			if strings.HasPrefix(appVersion, "V") {
				user.AddNotice(Text("New_Version") + ":" + appVersion + " , " + Text("Need_to_restart_the_application_to_be_available"))
			}
		}
	}()

}
