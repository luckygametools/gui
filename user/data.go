package user

import (
	"bytes"
	"crypto/aes"
	"encoding/gob"
	"gui/protocol"
	"gui/util"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

type ImportApp struct {
	AppId        uint32 `json:"appId"`
	DateIn       int64  `json:"dateIn"`
	IsFileImport bool   `json:"isFileImport"`
}

type UserData struct {
	I18n      string `json:"i18n"`
	SteamPath string `json:"steamPath"`
	UserName  string `json:"userName"`
	Password  string `json:"password"`
	//RecoveSteamOnExit      bool        `json:"recoveSteamOnExit"`
	SysAd                  MySysAd     `json:"sysAd"`
	ImportApps             []ImportApp `json:"importApps"`
	SortLocalAppIds        []uint32    `json:"sortLocalAppIds"`
	SteamClearCacheOnStart string      `json:"steamClearCacheOnStart"`
	AutoStartBySys         bool        `json:"autoStartBySys"`
	StartMinimized         bool        `json:"startMinimized"`
	TrunOnVideoSound       string      `json:"trunOnVideoSound"`
	Show18                 bool        `json:"show18"`
	SteamPowerMode         string      `json:"steamPowerMode"`
}

var userDataObj UserData
var lockUserData sync.Mutex

func GetUserData() UserData {
	return userDataObj
}

func InitUserData(language string, isInstall bool) {
	//Read from local file cache
	userDatFilePath := filepath.Join(util.GetMyAppdataFolder(), "user.dat")

	userDatFile, err := os.ReadFile(userDatFilePath)
	if err != nil {
		log.Println("[Warn] not found user.dat", err)
	} else {

		ciph, _ := aes.NewCipher([]byte("S team P o w e r"))
		userDatFileAes := util.SymmetricDecrypt(ciph, userDatFile)

		decoder := gob.NewDecoder(bytes.NewReader(userDatFileAes))
		err = decoder.Decode(&userDataObj)

		if err != nil {
			log.Println("[Error] Decode user.dat", err)
		}
	}

	if language != "" {
		userDataObj.I18n = language
	}

	if userDataObj.I18n == "" {
		userDataObj.I18n = util.GetLocale()
	}

	if userDataObj.SteamClearCacheOnStart == "" {
		userDataObj.SteamClearCacheOnStart = "true"
	}

	if userDataObj.TrunOnVideoSound == "" {
		userDataObj.TrunOnVideoSound = "true"
	}

	if userDataObj.SteamPowerMode == "" {
		userDataObj.SteamPowerMode = string(protocol.ESteamPowerMode_PURE)
	}

	if isInstall {
		userDataObj.Show18 = true
	}

}

func UpdateLocalAppIds(appids []uint32) []uint32 {
	if appids == nil || len(appids) == 0 {
		return userDataObj.SortLocalAppIds
	}

	if userDataObj.SortLocalAppIds == nil {
		userDataObj.SortLocalAppIds = appids
		flushUserData()
		return appids
	}

	if len(appids) == len(userDataObj.SortLocalAppIds) {
		hasDiff := false
		for i := range appids {
			if appids[i] != userDataObj.SortLocalAppIds[i] {
				hasDiff = true
				break
			}
		}
		if !hasDiff {
			return appids
		}
	}
	//Detected a new game
	var addNew []uint32
	for _, appid := range appids {
		has := false
		for _, slappid := range userDataObj.SortLocalAppIds {
			if slappid == appid {
				has = true
				break
			}
		}
		if !has {
			addNew = append(addNew, appid)
		}
	}

	if len(addNew) > 0 {
		userDataObj.SortLocalAppIds = append(addNew, userDataObj.SortLocalAppIds...)
	}

	if len(userDataObj.SortLocalAppIds) != len(appids) {
		var sortLocalAppIdsNew []uint32
		for _, slappid := range userDataObj.SortLocalAppIds {
			has := false
			for _, appid := range appids {
				if slappid == appid {
					has = true
					break
				}
			}
			if has {
				sortLocalAppIdsNew = append(sortLocalAppIdsNew, slappid)
			}
		}

		userDataObj.SortLocalAppIds = sortLocalAppIdsNew
	}

	flushUserData()
	return userDataObj.SortLocalAppIds
}

func SettingNewAd(sysAd SysAd) bool {
	if sysAd.Version != "" && userDataObj.SysAd.LastVersion != sysAd.Version {
		userDataObj.SysAd.LastVersion = sysAd.Version

		userDataObj.SysAd.Ads = sysAd.Ads
	tag:
		for _, notice := range sysAd.Notices {
			for _, seen := range userDataObj.SysAd.NoticeOfSeens {
				if seen.Notice == notice {
					continue tag
				}
			}
			userDataObj.SysAd.NoticeOfSeens = append([]NoticeOfSeen{NoticeOfSeen{
				notice, false,
			}}, userDataObj.SysAd.NoticeOfSeens...)
		}
		lenSeens := len(userDataObj.SysAd.NoticeOfSeens)

		if lenSeens > 10 {
			userDataObj.SysAd.NoticeOfSeens = userDataObj.SysAd.NoticeOfSeens[0:10]
		}

		flushUserData()
		return true
	}

	return false
}

func AddNotice(notice string) {
	for _, seen := range userDataObj.SysAd.NoticeOfSeens {
		if seen.Notice == notice {
			return
		}
	}
	userDataObj.SysAd.NoticeOfSeens = append([]NoticeOfSeen{NoticeOfSeen{
		notice, false,
	}}, userDataObj.SysAd.NoticeOfSeens...)

	lenSeens := len(userDataObj.SysAd.NoticeOfSeens)

	if lenSeens > 10 {
		userDataObj.SysAd.NoticeOfSeens = userDataObj.SysAd.NoticeOfSeens[0:10]
	}

	flushUserData()
}

func SettingAdNoticeViewed(notice string) {
	for i, _ := range userDataObj.SysAd.NoticeOfSeens {
		if userDataObj.SysAd.NoticeOfSeens[i].Notice == notice && !userDataObj.SysAd.NoticeOfSeens[i].Viewed {
			userDataObj.SysAd.NoticeOfSeens[i].Viewed = true
			flushUserData()
			return
		}
	}
}

func SettingSteamPowerMode(mode string) {
	if userDataObj.SteamPowerMode != mode {
		userDataObj.SteamPowerMode = mode
		flushUserData()
	}
}

func SettingI18n(i18n string) {
	if userDataObj.I18n != i18n {
		userDataObj.I18n = i18n
		flushUserData()
	}
}

/*func SettingRecoveSteamOnExit(recoveSteamOnExit bool) {
	if userDataObj.RecoveSteamOnExit != recoveSteamOnExit {
		userDataObj.RecoveSteamOnExit = recoveSteamOnExit
		flushUserData()
	}
}*/

func SettingSteamClearCacheOnStart(isClear bool) {
	if userDataObj.SteamClearCacheOnStart != strconv.FormatBool(isClear) {
		userDataObj.SteamClearCacheOnStart = strconv.FormatBool(isClear)
		flushUserData()
	}
}

func SettingStartMinimized(isStartMinimized bool) {
	if userDataObj.StartMinimized != isStartMinimized {
		userDataObj.StartMinimized = isStartMinimized
		flushUserData()
	}
}
func SettingTurnOnVideoSound(isTurnOnVideoSound bool) {
	if userDataObj.TrunOnVideoSound != strconv.FormatBool(isTurnOnVideoSound) {
		userDataObj.TrunOnVideoSound = strconv.FormatBool(isTurnOnVideoSound)
		flushUserData()
	}
}
func SettingShow18(isShow18 bool) {
	if userDataObj.Show18 != isShow18 {
		userDataObj.Show18 = isShow18
		flushUserData()
	}
}

func SettingAutoStartBySys(isAuto bool) {
	if userDataObj.AutoStartBySys != isAuto {
		userDataObj.AutoStartBySys = isAuto
		flushUserData()
	}
}

func SettingSteamPath(steamPath string) {
	if userDataObj.SteamPath != steamPath {
		userDataObj.SteamPath = steamPath
		flushUserData()
	}
}

func SettingAccount(username, password string) {
	if userDataObj.UserName != username || userDataObj.Password != password {
		userDataObj.UserName = username
		userDataObj.Password = password
		flushUserData()
	}
}

func ImportAppAndSave(isFileImport bool, appids ...uint32) {

	for _, appid := range appids {
		has := false
		for _, myApp := range userDataObj.ImportApps {
			if myApp.AppId == appid {
				has = true
				break
			}
		}
		if !has {
			userDataObj.ImportApps = append(userDataObj.ImportApps, ImportApp{
				AppId:        appid,
				DateIn:       time.Now().UnixMilli(),
				IsFileImport: isFileImport,
			})
		}
	}

	flushUserData()
}

func RemoveAppAndSave(appids ...uint32) bool {
	var newUseImportApps []ImportApp

	for _, myApp := range userDataObj.ImportApps {
		has := false
		for _, appid := range appids {
			if myApp.AppId == appid {
				has = true
				break
			}
		}
		if !has {
			newUseImportApps = append(newUseImportApps, myApp)
		}
	}

	userDataObj.ImportApps = newUseImportApps
	return flushUserData()
}

func flushUserData() bool {
	var userDataObjBuf bytes.Buffer
	encoder := gob.NewEncoder(&userDataObjBuf)
	err := encoder.Encode(userDataObj)
	if err != nil {
		log.Println("[Error]: serializing save user data :", err)
		return false
	}

	ciph, _ := aes.NewCipher([]byte("S team P o w e r"))
	userDatFileAes := util.SymmetricEncrypt(ciph, userDataObjBuf.Bytes())

	lockUserData.Lock()
	defer lockUserData.Unlock()

	err = os.WriteFile(filepath.Join(util.GetMyAppdataFolder(), "user.dat"), userDatFileAes, os.ModePerm)
	if err != nil {
		log.Println("[Error]: write save  user data :", err)
		return false
	}
	return true
}
