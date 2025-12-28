package protocol

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"encoding/json"
	"reflect"
	"strings"
	"sync/atomic"
	"time"
)

type TMsg int32

type SteamPowerMode string

const (
	ESteamPowerMode_PURE SteamPowerMode = "pure"
	ESteamPowerMode_HID  SteamPowerMode = "hid"

	TMsg_Unknow        TMsg = -1
	TMsg_HelloRequest  TMsg = 0
	TMsg_HelloResponse TMsg = 1

	TMsg_SteamSupportIdsRequest  TMsg = 2
	TMsg_SteamSupportIdsResponse TMsg = 3

	TMsg_SteamSupportGameInfosRequest  TMsg = 4
	TMsg_SteamSupportGameInfosResponse TMsg = 5

	TMsg_SteamImportAppIdsRequest  TMsg = 6
	TMsg_SteamImportAppIdsResponse TMsg = 7

	TMsg_SteamInitAppIdsRequest  TMsg = 66
	TMsg_SteamInitAppIdsResponse TMsg = 67

	TMsg_ApplicationStatusRequest  TMsg = 8
	TMsg_ApplicationStatusResponse TMsg = 9

	TMsg_ApplicationVersionRequest  TMsg = 10
	TMsg_ApplicationVersionResponse TMsg = 11

	TMsg_SteamInstallPathRequest  TMsg = 12
	TMsg_SteamInstallPathResponse TMsg = 13

	TMsg_RemoteDataRequest  TMsg = 14
	TMsg_RemoteDataResponse TMsg = 15

	TMsg_NotifyMsg  TMsg = 16
	TMsg_NotifyTray TMsg = 17

	TMsg_SteamRemoveAppIdsRequest  TMsg = 18
	TMsg_SteamRemoveAppIdsResponse TMsg = 19

	TMsg_SteamLaunchDRMGameRequest  TMsg = 20
	TMsg_SteamLaunchDRMGameResponse TMsg = 21

	TMsg_SpeedRunRequest  TMsg = 24
	TMsg_SpeedRunResponse TMsg = 25

	TMsg_SpeedAppListRequest  TMsg = 26
	TMsg_SpeedAppListResponse TMsg = 27

	TMsg_SpeedStopRequest  TMsg = 28
	TMsg_SpeedStopResponse TMsg = 29

	TMsg_SteamClearCacheOnStartRequest  TMsg = 30
	TMsg_SteamClearCacheOnStartResponse TMsg = 31

	TMsg_SteamChangePowerModeRequest  TMsg = 32
	TMsg_SteamChangePowerModeResponse TMsg = 33

	TMsg_OfflineRequest  TMsg = 34
	TMsg_OfflineResponse TMsg = 35

	TMsg_SteamLaunchOnlineGameRequest  TMsg = 36
	TMsg_SteamLaunchOnlineGameResponse TMsg = 37

	TMsg_SteamExportRequest  TMsg = 38
	TMsg_SteamExportResponse TMsg = 39

	TMsg_SteamImportRequest  TMsg = 40
	TMsg_SteamImportResponse TMsg = 41

	TMsg_I18NRequest  TMsg = 42
	TMsg_I18NResponse TMsg = 43

	TMsg_SteamGenDrmRequest  TMsg = 44
	TMsg_SteamGenDrmResponse TMsg = 45

	TMsg_SteamGenOnlineRequest  TMsg = 46
	TMsg_SteamGenOnlineResponse TMsg = 47
)

var nextMsgNo atomic.Int64

type BaseMsg struct {
	Code  TMsg  `json:"code"`
	MsgNo int64 `json:"msgNo"`
	Time  int64 `json:"time"`
}

type RetVal struct {
	Success bool   `json:"success"`
	Reason  string `json:"reason"`
}

var (
	RetSuccess = RetVal{
		Success: true,
	}
	RetFail = RetVal{
		Success: false,
		Reason:  "Default",
	}
)

type MsgCommonResponse struct {
	BaseMsg
	CommonRetVal RetVal `json:"commonRetVal"`
}

type ApplicationStatus struct {
	GuiUpdate    bool  `json:"guiUpdate"`
	KitUpdate    bool  `json:"kitUpdate"`
	SteamEnv     bool  `json:"steamEnv"`
	SteamStart   bool  `json:"steamStart"`
	SteamInject  uint8 `json:"steamInject"` //0:wait 1:success 2:error
	SteamConnect bool  `json:"steamConnect"`
	SteamLogin   bool  `json:"steamLogin"`
}

func (p *ApplicationStatus) Clone() *ApplicationStatus {
	return &ApplicationStatus{
		GuiUpdate:    p.GuiUpdate,
		KitUpdate:    p.KitUpdate,
		SteamStart:   p.SteamStart,
		SteamInject:  p.SteamInject,
		SteamConnect: p.SteamConnect,
		SteamLogin:   p.SteamLogin,
	}
}

type MsgApplicationStatusResponse struct {
	MsgCommonResponse
	ApplicationStatus ApplicationStatus `json:"applicationStatus"`
}

type NotifyMsg struct {
	MsgCommonResponse
	Position string `json:"position"` //newWindow   notification
	Level    int    `json:"level"`    //1:show 2:alert
	Type     int    `json:"type"`     //1:text 2:html
	Msg      string `json:"msg"`
	Duration int64  `json:"duration"` //0:forever   ms
}

type NotifyTray struct {
	MsgCommonResponse
	Icon         string `json:"icon"` //url base
	OpenUrlTitle string `json:"openUrlTitle"`
	OpenUrl      string `json:"openUrl"`
	Title        string `json:"title"`
	Note         string `json:"note"`
	Duration     int32  `json:"duration"` //0:long   >0:Short

}

type MsgHelloResponse struct {
	BaseMsg
	Key string `json:"key"`
}

type MsgSteamSupportIdsResponse struct {
	MsgCommonResponse
	Ids   []uint32 `json:"ids"`
	Auths []int64  `json:"auths"`
}

type MsgApplicationVersionResponse struct {
	MsgCommonResponse
	Version     string `json:"version"`
	NextVersion string `json:"nextVersion"`
}

type MsgRemoteDataRequest struct {
	BaseMsg
	FileType string `json:"filType"` //json aes pe
	FilePath string `json:"filPath"`
}

type MsgRemoteDataResponse struct {
	MsgCommonResponse
	Data []byte `json:"data"`
}

type MsgSteamInstallPathRequest struct {
	BaseMsg
	Path           string         `json:"path"`
	SteamPowerMode SteamPowerMode `json:"steamPowerMode"`
}

type MsgSteamInstallPathResponse struct {
	MsgCommonResponse
	PathOld string `json:"pathOld"`
}

type MsgSteamShowPlayingRequest struct {
	BaseMsg
	Show bool `json:"show"`
}

type MsgSteamClearCacheOnStart struct {
	BaseMsg
	Clear bool `json:"clear"`
}

type MsgSteamImportAppIdsRequest struct {
	BaseMsg
	AppId uint32 `json:"appId"`
	DCode string `json:"dCode"`
}

type MsgSteamInitAppIdsRequest struct {
	BaseMsg
	Ids []uint32 `json:"ids"`
}

type MsgSteamRemoveAppIdsRequest struct {
	BaseMsg
	Ids []uint32 `json:"ids"`
}

type MsgSteamLaunchDRMGameRequest struct {
	BaseMsg
	Id         uint32 `json:"id"`
	TicketData []byte `json:"ticketData"`
}

type MsgSteamLaunchOnlineGameRequest struct {
	BaseMsg
	Id         uint32 `json:"id"`
	TicketData []byte `json:"ticketData"`
}

type MsgSteamExportRequest struct {
	BaseMsg
	Id uint32 `json:"appid"`
}

type MsgSteamExportResponse struct {
	MsgCommonResponse
	Path       string   `json:"path"`
	AppendDlcs []uint32 `json:"appendDlcs"`
}

type MsgSteamGenDrmRequest struct {
	BaseMsg
	Id uint32 `json:"appid"`
}

type MsgSteamGenDrmResponse struct {
	MsgCommonResponse
	Code      string `json:"code"`
	ExpireSec uint32 `json:"expireSec"`
}

type MsgSteamGenOnlineRequest struct {
	BaseMsg
	Id uint32 `json:"appid"`
}

type MsgSteamGenOnlineResponse struct {
	MsgCommonResponse
	Code      string `json:"code"`
	ExpireSec uint32 `json:"expireSec"`
}

type MsgSteamImportRequest struct {
	BaseMsg
	Path string `json:"path"`
}

type MsgOfflineRequest struct {
	BaseMsg
	ProcessNames []string `json:"processNames"`
}

type MsgSteamSupportGameInfosRequest struct {
	BaseMsg
	Ids []uint32 `json:"ids"`
}

type MsgI18NRequest struct {
	BaseMsg
	I18nCode string `json:"i18nCode"`
}

type AppInfo struct {
	ID             uint32   `json:"id"`
	Name           string   `json:"name"`
	NameSecond     string   `json:"nameSecond"`
	ImageIcon      string   `json:"imageIcon"`
	ImageHeader    string   `json:"imageHeader"`
	ImageCapsule   string   `json:"imageCapsule"`
	ImageCapsuleV5 string   `json:"imageCapsuleV5"`
	WebSite        string   `json:"webSite"`
	DrmNotice      string   `json:"drmNotice"`
	Background     string   `json:"background"`
	BackgroundRaw  string   `json:"backgroundRaw"`
	Movies         []string `json:"movies"`
	Genres         []string `json:"genres"`
	Categories     []string `json:"categories"`
	Auth           int64    `json:"auth"`
	IsDrm          bool     `json:"isDrm"`
}

/*
GET https://store.steampowered.com/broadcast/ajaxgetappinfoforcap?appid=657200&feature=library-partner-events&cc=NL&l=english&origin=https:%2F%2Fsteamloopback.host
https://store.steampowered.com/api/appdetails?appids=2358720&l=schinese
*/

type MsgSteamSupportGameInfosResponse struct {
	MsgCommonResponse
	Infos []AppInfo `json:"infos"`
}

type MsgSteamChangePowerModeRequest struct {
	MsgCommonResponse
	Mode SteamPowerMode `json:"mode"`
}

/*
*
--------------------------------------------------Speed------------------------------------------------
*/
const (
	Speed_Type_FastOnly uint = 1
	Speed_Type_Reverse  uint = 2
	Speed_Type_Proxy    uint = 3
)

type SpeedDomainTest struct {
	Domain   string   `json:"domain"`
	Type     uint     `json:"type"`               //The acceleration type corresponding to the domain name 1:Normal acceleration 2:reverse proxy 3:CF
	Redicts  string   `json:"redicts"`            //Redirect domain name
	Iptables []string `json:"iptables,omitempty"` //List of direct IP addresses
}

type MsgSpeedRunRequest struct {
	BaseMsg
	SpeedDomainTests []SpeedDomainTest `json:"speedDomainTests"`
}

type SpeedDomainTestResult struct {
	Domain string `json:"domain"`
	FastIp string `json:"fastIp"`
	Delay  uint32 `json:"delay"`
}

type MsgSpeedRunResponse struct {
	MsgCommonResponse
	SpeedDomainTestResults []SpeedDomainTestResult `json:"speedDomainTestResults,omitempty"` //域名对应的加速延时
}

type SpeedInfo struct {
	Hosts            []string            `json:"hosts,omitempty"`
	DomainDNSRedicts map[string]string   `json:"domainDnsRedicts,omitempty"`
	Iptables         map[string][]string `json:"iptables,omitempty"`
}
type SpeedAppInfo struct {
	Name     string    `json:"name"`
	IndexUrl string    `json:"indexUrl"`
	IcoUrl   string    `json:"icoUrl"`
	Reverse  SpeedInfo `json:"reverse,omitempty"`
	Fastonly SpeedInfo `json:"fastonly,omitempty"`
}

func init() {
	gob.Register([]SpeedAppInfo{})
}

// MergeAppDomain Merge acceleration configurations for multiple applications/**
func MergeAppDomain(speedAppInfos []SpeedAppInfo) []SpeedDomainTest {
	var ret []SpeedDomainTest

	for _, speedAppinfo := range speedAppInfos {
		for _, host := range speedAppinfo.Fastonly.Hosts {
			ret = append(ret, SpeedDomainTest{
				Domain: host,
				Type:   Speed_Type_FastOnly,
			})
		}
		for key, val := range speedAppinfo.Fastonly.DomainDNSRedicts {
			ret = append(ret, SpeedDomainTest{
				Domain:  key,
				Type:    Speed_Type_FastOnly,
				Redicts: val,
			})
		}
		for key, val := range speedAppinfo.Fastonly.Iptables {
			for _, domain := range strings.Split(key, ",") {
				ret = append(ret, SpeedDomainTest{
					Domain:   domain,
					Type:     Speed_Type_FastOnly,
					Iptables: val,
				})
			}
		}

		for _, host := range speedAppinfo.Reverse.Hosts {
			ret = append(ret, SpeedDomainTest{
				Domain: host,
				Type:   Speed_Type_Reverse,
			})
		}
		for key, val := range speedAppinfo.Reverse.DomainDNSRedicts {
			ret = append(ret, SpeedDomainTest{
				Domain:  key,
				Type:    Speed_Type_Reverse,
				Redicts: val,
			})
		}
		for key, val := range speedAppinfo.Reverse.Iptables {
			for _, domain := range strings.Split(key, ",") {
				ret = append(ret, SpeedDomainTest{
					Domain:   domain,
					Type:     Speed_Type_Reverse,
					Iptables: val,
				})
			}
		}
	}

	return ret
}

type MsgSpeedAppListResponse struct {
	MsgCommonResponse
	SpeedAppInfos []SpeedAppInfo `json:"speedAppInfos,omitempty"` //List of apps that support acceleration by default in the system
}

/**
--------------------------------------------------Speed------------------------------------------------
*/

// UnSerialize Must be quoted/**
func UnSerialize(data []byte, protocolMsg interface{}) error {
	return json.Unmarshal(data, protocolMsg)
}

// Serialize Must be quoted/**
func Serialize(protocolMsg interface{}) []byte {
	buffer := bytes.NewBuffer(nil)

	t := reflect.ValueOf(protocolMsg)
	t = t.Elem()

	var fieldCode reflect.Value
	var fieldTime reflect.Value
	var fieldMsgNo reflect.Value

	field0 := t.Field(0)
	if field0.Type().Kind() != reflect.Struct {
		fieldCode = t.Field(0)
		fieldMsgNo = t.Field(1)
		fieldTime = t.Field(2)
	} else {
		//fieldCode = t.Field(0).FieldByName("Code")
		//fieldMsgNo = t.Field(0).FieldByName("MsgNo")
		//fieldTime = t.Field(0).FieldByName("Time")

		field00 := field0.Field(0)
		if field00.Type().Kind() != reflect.Struct {
			fieldCode = field0.Field(0)
			fieldMsgNo = field0.Field(1)
			fieldTime = field0.Field(2)
		} else {
			fieldCode = field00.Field(0)
			fieldMsgNo = field00.Field(1)
			fieldTime = field00.Field(2)
		}
	}

	if fieldMsgNo.IsZero() {
		fieldMsgNo.SetInt(nextMsgNo.Add(1))
	}
	fieldTime.SetInt(time.Now().Unix())
	code := int32(fieldCode.Int())

	marshal, _ := json.Marshal(protocolMsg)

	binary.Write(buffer, binary.LittleEndian, code)
	binary.Write(buffer, binary.LittleEndian, fieldMsgNo.Int())
	buffer.Write(marshal)

	return buffer.Bytes()
}

func GetCodeAndData(srcMsg []byte) (TMsg, int64, []byte) {
	buffer := bytes.NewBuffer(srcMsg)
	var code TMsg
	var msgNo int64
	binary.Read(buffer, binary.LittleEndian, &code)
	binary.Read(buffer, binary.LittleEndian, &msgNo)
	return code, msgNo, buffer.Bytes()
}
