package ui

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"github.com/energye/energy/v2/cef"
	"github.com/energye/energy/v2/cef/ipc"
	"github.com/energye/energy/v2/cef/ipc/context"
	"github.com/energye/energy/v2/cef/ipc/types"
	"github.com/energye/golcl/lcl"
	"github.com/lxn/win"
	"gui/protocol"
	"gui/user"
	"gui/util"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func bindJS() {
	//Monitor window status events
	ipc.On("window-max", func(context context.IContext) {
		bw := cef.BrowserWindow.GetWindowInfo(context.BrowserId())
		// The current IPC is executed in a non UI thread, and window control needs to be executed in the UI thread
		cef.RunOnMainThread(func() { bw.Maximize() })
		NofityFocusApp(true)
	})
	ipc.On("window-min", func(context context.IContext) {
		bw := cef.BrowserWindow.GetWindowInfo(context.BrowserId())
		cef.RunOnMainThread(func() { bw.Minimize() })
		NofityFocusApp(false)
	})

	//Monitor window closure event
	ipc.On("window-close", func(context context.IContext) {
		bw := cef.BrowserWindow.GetWindowInfo(context.BrowserId())
		bw.Hide()
		NofityFocusApp(false)
	})

	ipc.On("window-top", func(context context.IContext) {
		bw := cef.BrowserWindow.GetWindowInfo(context.BrowserId())
		if isWindowTop {
			isWindowTop = false
			win.SetWindowPos(win.HWND(bw.Handle()), win.HWND_NOTOPMOST, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE)
		} else {
			isWindowTop = true
			win.SetWindowPos(win.HWND(bw.Handle()), win.HWND_TOPMOST, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE)
		}
		NofityFocusApp(true)
	})
	ipc.On("window-quit", func(context context.IContext) {
		ExitApp()
	})

	ipc.On("showWebDialog", func(title string, width, height int, url string) {
		ShowWebDialog(title, width, height, url)
	})

	ipc.On("runShell", func(shell string) {
		cmd := exec.Command("cmd.exe", "/C", "start", shell)
		//Set SysProcAttr to hide windows
		cmd.SysProcAttr = &syscall.SysProcAttr{
			HideWindow: true,
		}
		err := cmd.Start()
		if err != nil {
			log.Printf("[Error]:run shell: %s %v \r\n", shell, err)
		}
	})

	ipc.On("openUrl", func(url string) {
		if strings.HasPrefix(url, "steam://") {
			RunSteamCMD(url, true)
			return
		}

		if !util.OpenUrl(url, false) {
			NofityApplicationStatusUpdate()
		}
	})

	type MyImportGameInfo struct {
		Appinfo      protocol.AppInfo `json:"appInfo"`
		DateIn       int64            `json:"dateIn"`
		IsFileImport bool             `json:"isFileImport"`
	}
	ipc.On("getMyImportGameInfos", func() string {
		var retList []MyImportGameInfo
		var myImportAppids []uint32
		for _, importApp := range user.GetUserData().ImportApps {
			appInfos := QueryAppInfos(importApp.AppId)
			var retVal *MyImportGameInfo
			if appInfos == nil {
				retVal = &MyImportGameInfo{Appinfo: protocol.AppInfo{ID: importApp.AppId, Name: "net error,wait and auto retrying"}, DateIn: importApp.DateIn, IsFileImport: importApp.IsFileImport}
			} else {
				retVal = &MyImportGameInfo{Appinfo: appInfos[0], DateIn: importApp.DateIn, IsFileImport: importApp.IsFileImport}
			}
			retList = append(retList, *retVal)
			myImportAppids = append(myImportAppids, importApp.AppId)
		}
		if myImportAppids != nil && len(myImportAppids) > 0 {
			InitAppIds(myImportAppids...)
		}

		marshal, _ := json.Marshal(retList)

		return string(marshal)
	}, types.OnOptions{Mode: types.MAsync})

	ipc.On("getMySettings", func() string {
		marshal, _ := json.Marshal(user.GetUserData())
		return string(marshal)
	}, types.OnOptions{Mode: types.MAsync})
	ipc.On("getApplicationVersion", GetApplicationVersion, types.OnOptions{Mode: types.MAsync})
	ipc.On("getSteamInstallPath", GetSteamInstallPath, types.OnOptions{Mode: types.MAsync})
	ipc.On("changeI18n", changeI18n, types.OnOptions{Mode: types.MAsync})
	ipc.On("clearAppCache", clearAppCache, types.OnOptions{Mode: types.MAsync})
	ipc.On("clearSteamCache", clearSteamCache, types.OnOptions{Mode: types.MAsync})
	//ipc.On("settingRecoveSteamOnExit", user.SettingRecoveSteamOnExit, types.OnOptions{Mode: types.MAsync})
	ipc.On("changeSteamPowerMode", changeSteamPowerMode, types.OnOptions{Mode: types.MAsync})

	ipc.On("switchSteamClearCacheOnStart", func(isClear bool) {
		user.SettingSteamClearCacheOnStart(isClear)
		settingSteamClearCacheOnStart(isClear)
	}, types.OnOptions{Mode: types.MAsync})
	ipc.On("switchAutoStartBySys", func(isAuto bool) string {
		retVal := settingSysAutoStart(isAuto)
		if retVal == "" {
			user.SettingAutoStartBySys(isAuto)
		}
		return retVal
	}, types.OnOptions{Mode: types.MAsync})

	ipc.On("switchStartMinimized", func(isStartMinimized bool) string {
		user.SettingStartMinimized(isStartMinimized)
		return ""
	}, types.OnOptions{Mode: types.MAsync})
	ipc.On("switchVideoSound", func(isTurnOnVideoSound bool) string {
		user.SettingTurnOnVideoSound(isTurnOnVideoSound)
		NofityVideoMuted(isTurnOnVideoSound)
		return ""
	}, types.OnOptions{Mode: types.MAsync})
	ipc.On("switchShow18", func(isShow18 bool) string {
		user.SettingShow18(isShow18)
		return ""
	}, types.OnOptions{Mode: types.MAsync})

	ipc.On("isTrunOnVideoSound", func() bool {
		return user.GetUserData().TrunOnVideoSound == "true"
	}, types.OnOptions{Mode: types.MAsync})
	ipc.On("isShow18", func(isShow18 bool) bool {
		return user.GetUserData().Show18
	}, types.OnOptions{Mode: types.MAsync})

	ipc.On("flushApplicationStatus", func() {
		var resquest protocol.BaseMsg
		resquest.Code = protocol.TMsg_ApplicationStatusRequest
		RequestMsg(protocol.Serialize(&resquest))
	}, types.OnOptions{Mode: types.MAsync})

	ipc.On("checkUpdate", checkUpdate, types.OnOptions{Mode: types.MAsync})
	ipc.On("checkAntivirus", checkAntivirus, types.OnOptions{Mode: types.MAsync})

	//分页初始化
	ipc.On("getSteamSupportGameInfos", func(data string) string {
		var appids []uint32
		err := json.Unmarshal([]byte(data), &appids)
		if err != nil {
			log.Printf("Error unmarshalling JSON: %v \r\n", err)
		}
		infos := QueryAppInfos(appids...)
		marshal, _ := json.Marshal(infos)
		return string(marshal)
	}, types.OnOptions{Mode: types.MAsync})

	ipc.On("getAllSteamSupportGameIds", QueryAllAppIds, types.OnOptions{Mode: types.MAsync})

	ipc.On("importAppId", func(callback string, appid uint32) {
		//text, err := clipboard.ReadAll()
		text := lcl.Clipboard.AsText()

		/*if err != nil {
			log.Println("Error reading clipboard:", err)
			if !strings.Contains(err.Error(), "completed successfully") {
				NofityAlertMsg(Text("Error reading clipboard:")+err.Error(), 2000)
			}
		}*/
		AsyncImportAppIds(callback, text, appid)
	}, types.OnOptions{Mode: types.MAsync})
	ipc.On("removeAppId", func(appid uint32) {
		user.RemoveAppAndSave(appid)
		var resquest protocol.MsgSteamRemoveAppIdsRequest
		resquest.Code = protocol.TMsg_SteamRemoveAppIdsRequest
		resquest.Ids = append(resquest.Ids, appid)

		RequestMsg(protocol.Serialize(&resquest))
	})

	ipc.On("getSysAd", func() user.MySysAd {
		return user.GetUserData().SysAd
	}, types.OnOptions{Mode: types.MSync})

	ipc.On("selectSteamRoot", func() map[string]interface{} {
		var retVal = make(map[string]interface{})
		directory := selectDirectory()
		if directory == "" {
			retVal["success"] = false
			return retVal
		}

		_, ok := settingSteamInstallPath(directory)

		if ok.Success {
			retVal["success"] = true
			retVal["selectPath"] = directory

			user.SettingSteamPath(directory)

			return retVal
		} else {
			retVal["success"] = false
			retVal["reason"] = Text(ok.Reason)
			return retVal
		}
	})

	ipc.On("enableDRMOrOnline", enableDRMOrOnline, types.OnOptions{Mode: types.MSync})
	ipc.On("launchDRMOrOnline", launchDRMOrOnline, types.OnOptions{Mode: types.MSync})

	ipc.On("getSpeedAppList", querySpeedAppList, types.OnOptions{Mode: types.MSync})

	ipc.On("switchBoost", switchBoost, types.OnOptions{Mode: types.MAsync})

	ipc.On("offlineGamePlatform", offlineGamePlatform, types.OnOptions{Mode: types.MAsync})

	ipc.On("markAsRead", markAsRead, types.OnOptions{Mode: types.MAsync})

	ipc.On("exportSteamGame", exportSteamGame, types.OnOptions{Mode: types.MAsync})
	ipc.On("genDrmSteamGame", genDrmSteamGame, types.OnOptions{Mode: types.MAsync})
	ipc.On("genOnlineSteamGame", genOnlineSteamGame, types.OnOptions{Mode: types.MAsync})

}

func markAsRead(notice string) string {
	user.SettingAdNoticeViewed(notice)
	return "success"
}

func exportSteamGame(appidStr string) string {
	appid, err := strconv.Atoi(appidStr)
	if err != nil {
		return "fuck,Appid not num"
	}
	var resquestMsg protocol.MsgSteamExportRequest
	resquestMsg.Code = protocol.TMsg_SteamExportRequest
	resquestMsg.Id = uint32(appid)
	if RequestMsg(protocol.Serialize(&resquestMsg)) {
		ch := make(chan protocol.MsgSteamExportResponse)

		JobMutex.Lock()
		JobHandlers[resquestMsg.MsgNo] = func(body []byte) error {
			var response protocol.MsgSteamExportResponse
			protocol.UnSerialize(body, &response)
			ch <- response
			return nil
		}
		JobMutex.Unlock()

		// Use the select statement to listen for channels and timeouts
		select {
		case response := <-ch:
			if !response.CommonRetVal.Success {
				log.Println("[Error]:TMsg_SteamExportRequest err:", response.CommonRetVal.Reason)
				return Text("Export Steam Game Fail") + ":" + Text(response.CommonRetVal.Reason)
			} else {
				retval := Text("Export Steam Game Success")
				dlcsLen := len(response.AppendDlcs)
				if dlcsLen != 0 {
					retval += "," + Text("Additional DLC export count") + ":" + strconv.Itoa(dlcsLen)
				}
				//打開 導出目錄
				util.OpenFolderAndSelectItem(response.Path)
				return retval + ":)"
			}
		case <-time.After(288 * time.Second):
			log.Println("[Warn]:TMsg_SteamExportRequest time out")
			return Text("Timeout")
		}
	}

	return "Error"
}

func genDrmSteamGame(appidStr string) protocol.MsgSteamGenDrmResponse {
	appid, err := strconv.Atoi(appidStr)
	retTmp := protocol.MsgSteamGenDrmResponse{}
	retTmp.CommonRetVal.Success = false
	if err != nil {
		retTmp.CommonRetVal.Reason = "fuck,Appid not num"
		return retTmp
	}
	var resquestMsg protocol.MsgSteamGenDrmRequest
	resquestMsg.Code = protocol.TMsg_SteamGenDrmRequest
	resquestMsg.Id = uint32(appid)
	if RequestMsg(protocol.Serialize(&resquestMsg)) {
		ch := make(chan protocol.MsgSteamGenDrmResponse)

		JobMutex.Lock()
		JobHandlers[resquestMsg.MsgNo] = func(body []byte) error {
			var response protocol.MsgSteamGenDrmResponse
			protocol.UnSerialize(body, &response)
			ch <- response
			return nil
		}
		JobMutex.Unlock()

		// Use the select statement to listen for channels and timeouts
		select {
		case response := <-ch:
			if !response.CommonRetVal.Success {
				log.Println("[Error]:TMsg_SteamGenDrmRequest err:", response.CommonRetVal.Reason)
			}
			return response

		case <-time.After(88 * time.Second):
			log.Println("[Warn]:TMsg_SteamGenDrmRequest time out")
			retTmp.CommonRetVal.Reason = Text("Timeout")
			return retTmp
		}
	}

	retTmp.CommonRetVal.Reason = Text("Error")
	return retTmp
}

func genOnlineSteamGame(appidStr string) protocol.MsgSteamGenOnlineResponse {
	appid, err := strconv.Atoi(appidStr)
	retTmp := protocol.MsgSteamGenOnlineResponse{}
	retTmp.CommonRetVal.Success = false
	if err != nil {
		retTmp.CommonRetVal.Reason = "fuck,Appid not num"
		return retTmp
	}
	var resquestMsg protocol.MsgSteamGenOnlineRequest
	resquestMsg.Code = protocol.TMsg_SteamGenOnlineRequest
	resquestMsg.Id = uint32(appid)
	if RequestMsg(protocol.Serialize(&resquestMsg)) {
		ch := make(chan protocol.MsgSteamGenOnlineResponse)

		JobMutex.Lock()
		JobHandlers[resquestMsg.MsgNo] = func(body []byte) error {
			var response protocol.MsgSteamGenOnlineResponse
			protocol.UnSerialize(body, &response)
			ch <- response
			return nil
		}
		JobMutex.Unlock()

		// Use the select statement to listen for channels and timeouts
		select {
		case response := <-ch:
			if !response.CommonRetVal.Success {
				log.Println("[Error]:TMsg_SteamGenOnlineRequest err:", response.CommonRetVal.Reason)
			}
			return response

		case <-time.After(88 * time.Second):
			log.Println("[Warn]:TMsg_SteamGenOnlineRequest time out")
			retTmp.CommonRetVal.Reason = Text("Timeout")
			return retTmp
		}
	}

	retTmp.CommonRetVal.Reason = Text("Error")
	return retTmp
}

func offlineGamePlatform() string {
	if !util.IsAdmin() {
		return Text("This feature requires administrator privileges to start. Please exit and right-click to start as an administrator")
	}
	var resquestMsg protocol.MsgOfflineRequest
	resquestMsg.Code = protocol.TMsg_OfflineRequest
	resquestMsg.ProcessNames = append(resquestMsg.ProcessNames, "upc.exe")

	if RequestMsg(protocol.Serialize(&resquestMsg)) {
		ch := make(chan protocol.MsgCommonResponse)

		JobMutex.Lock()
		JobHandlers[resquestMsg.MsgNo] = func(body []byte) error {
			var response protocol.MsgCommonResponse
			protocol.UnSerialize(body, &response)
			ch <- response
			return nil
		}
		JobMutex.Unlock()

		// Use the select statement to listen for channels and timeouts
		select {
		case response := <-ch:
			if !response.CommonRetVal.Success {
				log.Println("[Error]:TMsg_OfflineRequest err:", response.CommonRetVal.Reason)
				return Text("Game Platform Offline Fail") + ":" + Text(response.CommonRetVal.Reason)
			} else {
				return ""
			}
		case <-time.After(88 * time.Second):
			log.Println("[Warn]:TMsg_OfflineRequest time out")
			return Text("Timeout")
		}
	}

	return "Error"
}

func enableDRMOrOnline(appid uint32) bool {
	//text, err := clipboard.ReadAll()
	text := lcl.Clipboard.AsText()
	/*if err != nil {
		log.Println("Error reading clipboard:", err)
		if !strings.Contains(err.Error(), "completed successfully") {
			NofityAlertMsg(Text("Error reading clipboard:")+err.Error(), 2000)
		}
		return false
	}*/

	bytesAppid := make([]byte, 4)
	binary.BigEndian.PutUint32(bytesAppid, appid)

	hexAppid := hex.EncodeToString(bytesAppid)
	if strings.HasPrefix(text, "lgt"+hexAppid) || strings.HasPrefix(text, "lot"+hexAppid) {
		return true
	}

	return false
}

func launchDRMOrOnline(appid uint32) {
	text := lcl.Clipboard.AsText()
	/*if err != nil {
		log.Println("Error reading clipboard:", err)
		NofityAlertMsg(Text("Error reading clipboard:"+err.Error()), 2000)
		return
	}*/

	bytesAppid := make([]byte, 4)
	binary.BigEndian.PutUint32(bytesAppid, appid)

	textPrefix := "lgt" + hex.EncodeToString(bytesAppid)
	if strings.HasPrefix(text, textPrefix) {
		go func() {
			var resquestMsg protocol.MsgSteamLaunchDRMGameRequest
			resquestMsg.Code = protocol.TMsg_SteamLaunchDRMGameRequest
			resquestMsg.Id = appid
			resquestMsg.TicketData = []byte(text[len(textPrefix):])

			if RequestMsg(protocol.Serialize(&resquestMsg)) {
				ch := make(chan protocol.MsgCommonResponse)

				JobMutex.Lock()
				JobHandlers[resquestMsg.MsgNo] = func(body []byte) error {

					var steamResponse protocol.MsgCommonResponse
					protocol.UnSerialize(body, &steamResponse)
					ch <- steamResponse
					return nil
				}
				JobMutex.Unlock()

				// Use the select statement to listen for channels and timeouts
				select {
				case msg := <-ch:
					//run steam
					if !msg.CommonRetVal.Success {
						NofityAlertMsg(Text(msg.CommonRetVal.Reason), 2000)
					} else {
						RunSteamCMD("steam://rungameid/"+strconv.FormatUint(uint64(appid), 10), false)
					}
					return
				case <-time.After(30 * time.Second):
					NofityAlertMsg(Text("timeout"), 2000)
					return
				}
			} else {
				NofityAlertMsg(Text("error"), 2000)
			}
		}()

		return
	}
	textPrefix = "lot" + hex.EncodeToString(bytesAppid)
	if strings.HasPrefix(text, textPrefix) {
		go func() {
			var resquestMsg protocol.MsgSteamLaunchOnlineGameRequest
			resquestMsg.Code = protocol.TMsg_SteamLaunchOnlineGameRequest
			resquestMsg.Id = appid
			resquestMsg.TicketData = []byte(text[len(textPrefix):])

			if RequestMsg(protocol.Serialize(&resquestMsg)) {
				ch := make(chan protocol.MsgCommonResponse)

				JobMutex.Lock()
				JobHandlers[resquestMsg.MsgNo] = func(body []byte) error {

					var steamResponse protocol.MsgCommonResponse
					protocol.UnSerialize(body, &steamResponse)
					ch <- steamResponse
					return nil
				}
				JobMutex.Unlock()

				//Use the select statement to listen for channels and timeouts
				select {
				case msg := <-ch:
					//run steam
					if !msg.CommonRetVal.Success {
						NofityAlertMsg(Text(msg.CommonRetVal.Reason), 2000)
					} else {
						RunSteamCMD("steam://rungameid/"+strconv.FormatUint(uint64(appid), 10), false)
					}
					return
				case <-time.After(30 * time.Second):
					NofityAlertMsg(Text("timeout"), 2000)
					return
				}
			} else {
				NofityAlertMsg(Text("error"), 2000)
				return
			}
		}()

		return
	}

	NofityAlertMsg(Text("clipboard content format is incorrect"), 2000)
	return
}

func switchBoost(data string) string {
	if !util.IsAdmin() {
		return Text("This feature requires administrator privileges to start. Please exit and right-click to start as an administrator")
	}

	var speedAppinfos []protocol.SpeedAppInfo
	if data != "" {
		err := json.Unmarshal([]byte(data), &speedAppinfos)
		if err != nil {
			log.Printf("[Error]: switchBoost unmarshalling JSON: %v", err)
			return Text("Speed Arg Error")
		}

		var resquestMsg protocol.MsgSpeedRunRequest
		resquestMsg.Code = protocol.TMsg_SpeedRunRequest
		resquestMsg.SpeedDomainTests = protocol.MergeAppDomain(speedAppinfos)

		if RequestMsg(protocol.Serialize(&resquestMsg)) {
			ch := make(chan protocol.MsgSpeedRunResponse)

			JobMutex.Lock()
			JobHandlers[resquestMsg.MsgNo] = func(body []byte) error {
				var response protocol.MsgSpeedRunResponse
				protocol.UnSerialize(body, &response)
				ch <- response
				return nil
			}
			JobMutex.Unlock()

			// Use the select statement to listen for channels and timeouts
			select {
			case response := <-ch:
				if !response.CommonRetVal.Success {
					log.Println("[Error]:TMsg_SpeedAppListRequest System 443 port conflict:", response.CommonRetVal.Reason)

					return Text("System 443 port conflict, please exit ") + Text(response.CommonRetVal.Reason)
				}
			case <-time.After(88 * time.Second):
				log.Println("[Warn]:TMsg_SpeedRunRequest time out")
				return Text("Timeout")
			}
		} else {
			log.Println("[Warn]:TMsg_SpeedRunRequest write fail")
		}

	} else {
		var resquestMsg protocol.BaseMsg
		resquestMsg.Code = protocol.TMsg_SpeedStopRequest

		if RequestMsg(protocol.Serialize(&resquestMsg)) {
			ch := make(chan protocol.MsgCommonResponse)

			JobMutex.Lock()
			JobHandlers[resquestMsg.MsgNo] = func(body []byte) error {
				var response protocol.MsgCommonResponse
				protocol.UnSerialize(body, &response)
				ch <- response

				return nil
			}
			JobMutex.Unlock()

			// Use the select statement to listen for channels and timeouts
			select {
			case response := <-ch:
				if !response.CommonRetVal.Success {
					log.Println("[Error]:TMsg_SpeedStopRequest :", response.CommonRetVal.Reason)
					return Text(response.CommonRetVal.Reason)
				}

			case <-time.After(30 * time.Second):
				log.Println("[Warn]:TMsg_SpeedStopRequest time out")
				return Text("Timeout")
			}
		} else {
			log.Println("[Warn]:TMsg_SpeedStopRequest write fail")
		}
	}

	return ""
}

func settingSysAutoStart(isAuto bool) string {

	err := util.AutoStart("LuckyGameTools", !isAuto)

	if err != nil {
		log.Printf("[Error]: setting Auto Start %t %v \r\n", isAuto, err)
		if !isAuto && strings.Contains(err.Error(), "The system cannot find the file specified") {
			return ""
		}
		return Text("setting auto start fail") + ":" + err.Error()
	}

	return ""
}

func querySpeedAppList(isFlush bool) string {
	//Search for remote default apps
	var resquestMsg protocol.BaseMsg
	resquestMsg.Code = protocol.TMsg_SpeedAppListRequest

	var retVal []protocol.SpeedAppInfo

	if RequestMsg(protocol.Serialize(&resquestMsg)) {
		ch := make(chan []protocol.SpeedAppInfo)

		JobMutex.Lock()
		JobHandlers[resquestMsg.MsgNo] = func(body []byte) error {
			var response protocol.MsgSpeedAppListResponse
			protocol.UnSerialize(body, &response)
			if !response.CommonRetVal.Success {
				log.Println("[Error]:TMsg_SpeedAppListRequest :", response.CommonRetVal.Reason)
				if isFlush {
					NofityAlertMsg(Text("Get Speed App List Error")+" : "+response.CommonRetVal.Reason, 2000)
				}
			}
			ch <- response.SpeedAppInfos
			return nil
		}
		JobMutex.Unlock()

		// Use the select statement to listen for channels and timeouts
		select {
		case msg := <-ch:
			retVal = append(retVal, msg...)
		case <-time.After(30 * time.Second):
			log.Println("[Warn]:TMsg_SpeedAppListRequest time out")
		}
	} else {
		log.Println("[Warn]:TMsg_SpeedAppListRequest write fail")
	}
	//todo Apps added by local users themselves

	//fixme Directly return the object, as null values will crash
	marshal, _ := json.Marshal(retVal)

	return string(marshal)
}

func settingSteamClearCacheOnStart(isClear bool) {
	var resquest protocol.MsgSteamClearCacheOnStart
	resquest.Code = protocol.TMsg_SteamClearCacheOnStartRequest
	resquest.Clear = isClear
	RequestMsg(protocol.Serialize(&resquest))
}

func selectDirectory() string {
	if ok, dir := lcl.SelectDirectory2(Text("Select Steam Directory"), "", true); ok {
		log.Println("Select Steam Directory:", dir)
		return dir

	}
	return ""
}

func checkAntivirus() bool {
	return util.CheckAntivirus()
}

func checkUpdate() bool {
	checkUpdateResp := RequestHttp("/api/update/check")
	if checkUpdateResp == "no" {
		return false
	}
	return true
}

func clearAppCache() bool {
	appdataFolder := util.GetMyAppdataFolder()

	os.Remove(filepath.Join(appdataFolder, "GamePower.tmp.exe"))
	os.Remove(filepath.Join(appdataFolder, "GamePowerGui.tmp.exe"))
	//os.Remove(filepath.Join(appdataFolder, "config.dat"))
	os.Remove(filepath.Join(appdataFolder, "hid.dll.code"))
	os.Remove(filepath.Join(appdataFolder, "hid64.dll.code"))
	time.Sleep(time.Millisecond * 100)
	return true
}

func clearSteamCache() bool {
	appdataFolder := util.GetMyAppdataFolder()
	os.Remove(filepath.Join(appdataFolder, "steam.appinfo.vdf"))
	os.Remove(filepath.Join(appdataFolder, "steam.packageinfo.vdf"))
	steamInstallPath := GetSteamInstallPath()
	os.Remove(filepath.Join(steamInstallPath, "appcache", "appinfo.vdf"))
	os.Remove(filepath.Join(steamInstallPath, "appcache", "packageinfo.vdf"))
	time.Sleep(time.Millisecond * 100)
	return true
}

func GetSteamInstallPath() string {
	if user.GetUserData().SteamPath != "" {
		return user.GetUserData().SteamPath
	}
	path, _ := settingSteamInstallPath("")
	return path
}

func changeSteamPowerMode(mode string) {
	user.SettingSteamPowerMode(mode)
	//Notify kit to switch injection mode
	var resquestMsg protocol.MsgSteamChangePowerModeRequest
	resquestMsg.Code = protocol.TMsg_SteamChangePowerModeRequest
	resquestMsg.Mode = protocol.SteamPowerMode(mode)

	if RequestMsg(protocol.Serialize(&resquestMsg)) {
		ch := make(chan protocol.MsgCommonResponse)

		JobMutex.Lock()
		JobHandlers[resquestMsg.MsgNo] = func(body []byte) error {
			var steamResponse protocol.MsgCommonResponse
			protocol.UnSerialize(body, &steamResponse)
			ch <- steamResponse
			return nil
		}
		JobMutex.Unlock()
		// Use the select statement to listen for channels and timeouts
		select {
		case msg := <-ch:
			log.Printf("[info]: changeSteamPowerMode mode:%s return:%s  \n", mode, msg.CommonRetVal.Reason)
			return
		case <-time.After(10 * time.Second):
			return
		}
	}

}

func changeI18n(i18nCode string) {
	user.SettingI18n(i18nCode)
	InitI18n(i18nCode)
	FlushWebView()
	FlushTray()
	//Send message notification kit
	settingI18n(i18nCode)
}

func settingI18n(i18nCode string) {
	go func() {
		var resquestMsg protocol.MsgI18NRequest
		resquestMsg.Code = protocol.TMsg_I18NRequest
		resquestMsg.I18nCode = i18nCode

		if RequestMsg(protocol.Serialize(&resquestMsg)) {
			ch := make(chan protocol.MsgCommonResponse)

			JobMutex.Lock()
			JobHandlers[resquestMsg.MsgNo] = func(body []byte) error {
				var msgResponse protocol.MsgCommonResponse
				protocol.UnSerialize(body, &msgResponse)
				ch <- msgResponse
				return nil
			}
			JobMutex.Unlock()

			//  Use the select statement to listen for channels and timeouts
			select {
			case <-ch:
				log.Println("[info]: setting I18n ", i18nCode, " success")
				return
			case <-time.After(10 * time.Second):
				log.Println("[error]: setting I18n time out")
				return
			}
		}
	}()

}

func settingSteamInstallPath(installPath string) (string, protocol.RetVal) {
	var resquestMsg protocol.MsgSteamInstallPathRequest
	resquestMsg.Code = protocol.TMsg_SteamInstallPathRequest
	resquestMsg.Path = installPath
	resquestMsg.SteamPowerMode = protocol.SteamPowerMode(user.GetUserData().SteamPowerMode)

	if RequestMsg(protocol.Serialize(&resquestMsg)) {
		ch := make(chan protocol.MsgSteamInstallPathResponse)

		JobMutex.Lock()
		JobHandlers[resquestMsg.MsgNo] = func(body []byte) error {
			var steamResponse protocol.MsgSteamInstallPathResponse
			protocol.UnSerialize(body, &steamResponse)
			ch <- steamResponse
			return nil
		}
		JobMutex.Unlock()

		// Use the select statement to listen for channels and timeouts
		select {
		case msg := <-ch:
			return msg.PathOld, msg.CommonRetVal
		case <-time.After(10 * time.Second):
			return "", protocol.RetFail
		}
	}

	return "", protocol.RetFail
}

func GetApplicationVersion() string {
	var resquestMsg protocol.BaseMsg
	resquestMsg.Code = protocol.TMsg_ApplicationVersionRequest

	if RequestMsg(protocol.Serialize(&resquestMsg)) {
		ch := make(chan protocol.MsgApplicationVersionResponse)

		JobMutex.Lock()
		JobHandlers[resquestMsg.MsgNo] = func(body []byte) error {
			var response protocol.MsgApplicationVersionResponse
			protocol.UnSerialize(body, &response)
			ch <- response
			return nil
		}
		JobMutex.Unlock()

		// Use the select statement to listen for channels and timeouts
		select {
		case msg := <-ch:
			version := ""
			if len(msg.Version) < 6 {
				version = "V0.0.0.0"
			} else {
				version = "V" + msg.Version[0:1] + "." + msg.Version[1:3] + "." + msg.Version[3:5] + "." + msg.Version[5:]
			}
			nextVersion := ""

			ver, err := util.GetFileVersion()
			softVersion := ""
			if err == nil {
				softVersion = "[" + ver + "]"
			}

			if len(msg.NextVersion) < 6 {
				nextVersion = "V-unknow"
			} else {
				nextVersion = "V" + msg.NextVersion[0:1] + "." + msg.NextVersion[1:3] + "." + msg.NextVersion[3:5] + "." + msg.NextVersion[5:]
			}
			return version + "," + nextVersion + "," + softVersion
		case <-time.After(20 * time.Second):
			return Text("Timeout") + "," + Text("Timeout")
		}
	}

	return " , "
}

func QueryAllAppIds() []uint32 {
	var resquestMsg protocol.BaseMsg
	resquestMsg.Code = protocol.TMsg_SteamSupportIdsRequest

	if RequestMsg(protocol.Serialize(&resquestMsg)) {
		ch := make(chan []uint32)
		var appidAuthMap = make(map[uint32]int64)
		JobMutex.Lock()
		JobHandlers[resquestMsg.MsgNo] = func(body []byte) error {
			var steamResponse protocol.MsgSteamSupportIdsResponse
			protocol.UnSerialize(body, &steamResponse)
			for i := range steamResponse.Auths {
				appidAuthMap[steamResponse.Ids[i]] = steamResponse.Auths[i]
			}
			ch <- steamResponse.Ids
			return nil
		}
		JobMutex.Unlock()

		// Use the select statement to listen for channels and timeouts
		select {
		case msg := <-ch:
			if len(msg) == 0 {
				log.Println("[warn]: SupportIdsRequest None use cache")
			}
			//Update the locally sorted game list
			sortIds := user.UpdateLocalAppIds(msg)

			if !user.GetUserData().Show18 {
				var newAppids []uint32

				for _, appid := range sortIds {
					auth, ok := appidAuthMap[appid]
					if ok && auth > 0 {
						continue
					}
					newAppids = append(newAppids, appid)
				}

				return newAppids
			}

			return sortIds
		case <-time.After(30 * time.Second):
			NofityAlertMsg(Text("Getting the latest game list has timed out and will use the locally cached game list")+"!", 2000)

			return user.UpdateLocalAppIds(nil)
		}
	}

	return nil
}

func AsyncImportAppIds(callback, dCode string, appid uint32) {
	go func() {
		var resquest protocol.MsgSteamImportAppIdsRequest
		resquest.Code = protocol.TMsg_SteamImportAppIdsRequest
		resquest.AppId = appid
		resquest.DCode = dCode

		if RequestMsg(protocol.Serialize(&resquest)) {
			ch := make(chan protocol.RetVal)

			JobMutex.Lock()
			JobHandlers[resquest.MsgNo] = func(body []byte) error {
				var steamResponse protocol.MsgCommonResponse
				protocol.UnSerialize(body, &steamResponse)
				ch <- steamResponse.CommonRetVal
				return nil
			}
			JobMutex.Unlock()

			// Use the select statement to listen for channels and timeouts
			select {
			case msg := <-ch:
				if msg.Success {
					// save userdata
					user.ImportAppAndSave(false, appid)
				}
				marshal, _ := json.Marshal(msg)
				//ipc.Emit(callback, "(JSON.parse(`"+string(marshal)+"`))")
				cef.BrowserWindow.MainWindow().Chromium().ExecuteJavaScript(callback+"(JSON.parse(`"+string(marshal)+"`))", "", 0)

			case <-time.After(444 * time.Second):
				var msg = protocol.RetVal{
					Success: false,
					Reason:  Text("Time Out"),
				}
				marshal, _ := json.Marshal(msg)

				cef.BrowserWindow.MainWindow().Chromium().ExecuteJavaScript(callback+"(JSON.parse(`"+string(marshal)+"`))", "", 0)
			}
		} else {
			var msg = protocol.RetVal{
				Success: false,
				Reason:  Text("Lose Connect"),
			}
			marshal, _ := json.Marshal(msg)
			cef.BrowserWindow.MainWindow().Chromium().ExecuteJavaScript(callback+"(JSON.parse(`"+string(marshal)+"`))", "", 0)
		}
	}()
}

func InitAppIds(appids ...uint32) protocol.RetVal {
	var resquest protocol.MsgSteamInitAppIdsRequest
	resquest.Code = protocol.TMsg_SteamInitAppIdsRequest
	resquest.Ids = append(resquest.Ids, appids...)

	if RequestMsg(protocol.Serialize(&resquest)) {
		ch := make(chan protocol.RetVal)

		JobMutex.Lock()
		JobHandlers[resquest.MsgNo] = func(body []byte) error {
			var steamResponse protocol.MsgCommonResponse
			protocol.UnSerialize(body, &steamResponse)
			ch <- steamResponse.CommonRetVal
			return nil
		}
		JobMutex.Unlock()

		// Use the select statement to listen for channels and timeouts
		select {
		case msg := <-ch:
			if msg.Success {
				// save userdata
				//user.ImportAppAndSave(false, appids...)
			}
			return msg
		case <-time.After(30 * time.Second):
			return protocol.RetVal{Success: false, Reason: Text("Time Out")}
		}
	}

	return protocol.RetVal{Success: false, Reason: Text("Lose Connect")}
}

func QueryAppInfos(appIds ...uint32) []protocol.AppInfo {
	var steamGameInfosResquest protocol.MsgSteamSupportGameInfosRequest
	steamGameInfosResquest.Code = protocol.TMsg_SteamSupportGameInfosRequest
	steamGameInfosResquest.Ids = appIds

	if RequestMsg(protocol.Serialize(&steamGameInfosResquest)) {
		ch := make(chan []protocol.AppInfo)

		JobMutex.Lock()
		JobHandlers[steamGameInfosResquest.MsgNo] = func(body []byte) error {
			var steamResponse protocol.MsgSteamSupportGameInfosResponse
			protocol.UnSerialize(body, &steamResponse)
			ch <- steamResponse.Infos
			return nil
		}
		JobMutex.Unlock()

		// Use the select statement to listen for channels and timeouts
		select {
		case msg := <-ch:
			return msg
		case <-time.After(88 * time.Second):
			return nil
		}
	}

	return nil
}
