package ui

import (
	"crypto/aes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"encoding/json"
	"encoding/pem"
	"errors"
	"github.com/energye/golcl/lcl"
	"github.com/energye/golcl/lcl/win"
	"github.com/gorilla/websocket"
	"gui/protocol"
	"gui/user"
	"gui/util"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

var (
	lockForWebsocketWriter sync.Mutex
	muConnServer           sync.Mutex
	connServer             *websocket.Conn

	rsaPivateKey *rsa.PrivateKey

	aesKey string

	JobHandlers map[int64]func(msg []byte) error
	JobMutex    sync.Mutex
)

func init() {
	privatePem := `-----BEGIN PRIVATE KEY-----
Open source is not easy, and RSA keys are required to 
communicate with Kit properly. If you need further 
learning, you can contact the author to obtain it for free
開源不易，此處需要RSA的金鑰才能和Kit正常通信，如需要進一步學習的朋友，可聯繫作者免費獲取
-----END PRIVATE KEY-----
`
	block, _ := pem.Decode([]byte(privatePem))
	pkcs8PrivateKey, _ := x509.ParsePKCS8PrivateKey(block.Bytes)
	rsaPivateKey = pkcs8PrivateKey.(*rsa.PrivateKey)

	JobHandlers = make(map[int64]func([]byte) error)
}

var localDomain = []string{"127.0.0.1", "localhost", "localhost.ptlogin2.qq.com"}

func initProcessMsg() {
	var isRetrying = false
	var retryTimes = 0

	go autoFlushSysAd()
	for {
		var err error
		//优化使用随机端口
		dialer := websocket.Dialer{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true, //Ignore TLS certificate verification
			},
			HandshakeTimeout: time.Second * 5,
		}
		muConnServer.Lock()
		connServer, _, err = dialer.Dial("wss://"+localDomain[retryTimes%len(localDomain)]+":"+strconv.Itoa(LocalPort)+"/ws/", nil)
		muConnServer.Unlock()
		//https://localhost.ptlogin2.qq.com
		if err != nil {
			if !isRetrying {
				log.Println("[Error]: connecting to Websocket Server retry after gap 800ms -->", err)
				isRetrying = true
			}
		} else {
			retryTimes = 0
			isRetrying = false

			log.Println("[Info]: connecting to Websocket Server Success")

			ok, err := handshake()
			if err != nil {
				log.Println("[Error]: handshake fail:", err)
				closeServerConn()
				return
			}
			if !ok {
				log.Println("[Error]: handshake fail")
				closeServerConn()
				continue
			}
			log.Println("[Info]: handshake to Websocket Server Success")
			go initConn()

			for {
				messageType, message, err := connServer.ReadMessage()

				if websocket.CloseMessage == messageType {
					if len(message) >= 2 {
						closeCode := int(binary.BigEndian.Uint16(message))
						closeText := string(message[2:])
						log.Printf("[Warn]: connect is close code:%d,reason:%s \r\n", closeCode, closeText)

					} else {
						log.Println("[Warn]: connect is close")
					}
					break
				}

				if err != nil {
					log.Println("[Error]: read msg from ws fail:", err)
					break
				}

				if websocket.BinaryMessage != messageType {
					log.Println("[Error]: read msg from ws fail messageType:", messageType)
					break
				}

				err = ReciveMsg(message)

				if err != nil {
					log.Println("[Warn]: process msg from ws fail:", err)
					break
				}
			}

			closeServerConn()
		}

		retryTimes++
		if retryTimes == 5 || retryTimes == 10 {
			//Start the kit once
			sysProcAttr := &syscall.SysProcAttr{HideWindow: true}
			attr := &os.ProcAttr{}
			attr.Files = append(attr.Files, os.Stdin, os.Stdout, os.Stderr)
			attr.Sys = sysProcAttr
			gamePowerExePath := filepath.Join(util.GetCurRunDir(), "GamePower.exe")
			util.RecoverKitExe()

			err, _ := util.CreateProcess(gamePowerExePath+" --proxyPort="+strconv.Itoa(LocalPort), false)
			if err != nil {
				log.Println("[ERROR]: restart run kit GamePower.exe ", err)
			}
		}
		if retryTimes >= 25 {
			if util.IsRuning("GamePower.exe") {
				if !NofityAlertMsg(Text("Kit_Connect_error"), 2000) {
					lcl.Application.MessageBox(Text("Kit_Connect_error"), Text("Error"), win.MB_ICONERROR|win.MB_TOPMOST)
				}
			} else {
				if util.FileExists(filepath.Join(util.GetCurRunDir(), "GamePower.exe")) {
					if !NofityAlertMsg(Text("Kit_shutdown"), 2000) {
						lcl.Application.MessageBox(Text("Kit_shutdown"), Text("Error"), win.MB_ICONERROR|win.MB_TOPMOST)
					}
				} else {
					if !NofityAlertMsg(Text("Kit_Not_Exist"), 2000) {
						lcl.Application.MessageBox(Text("Kit_Not_Exist"), Text("Error"), win.MB_ICONERROR|win.MB_TOPMOST)
					}
				}

			}

		}
		if retryTimes >= 50 {
			if util.IsRuning("GamePower.exe") {
				lcl.Application.MessageBox(Text("Kit_Connect_error"), Text("Error"), win.MB_ICONERROR|win.MB_TOPMOST)

			} else {
				if util.FileExists(filepath.Join(util.GetCurRunDir(), "GamePower.exe")) {
					lcl.Application.MessageBox(Text("Kit_shutdown"), Text("Error"), win.MB_ICONERROR|win.MB_TOPMOST)
				} else {
					lcl.Application.MessageBox(Text("Kit_Not_Exist"), Text("Error"), win.MB_ICONERROR|win.MB_TOPMOST)
				}
			}
		}
		time.Sleep(time.Millisecond * 1000)
	}

}

func closeServerConn() {
	log.Println("[Warn]: Websocket Serve connect is close, retry after 800ms")
	muConnServer.Lock()

	connServer.Close()
	connServer = nil

	muConnServer.Unlock()
	JobMutex.Lock()
	JobHandlers = make(map[int64]func([]byte) error)
	JobMutex.Unlock()
}

func autoFlushSysAd() {
	if len(user.GetUserData().SysAd.Ads) == 0 {
		time.Sleep(time.Second * 1)
	} else {
		time.Sleep(time.Second * 5)
	}
	ticker := time.NewTicker(time.Minute * 5)
	for {
		flushSysAd()
		<-ticker.C
	}
}

func flushSysAd() {
	var resquestMsg protocol.MsgRemoteDataRequest
	resquestMsg.Code = protocol.TMsg_RemoteDataRequest
	resquestMsg.FilePath = user.SYS_AD_FILE_PATH + "?v=" + strconv.Itoa(int(time.Now().Unix()))
	resquestMsg.FileType = "json"

	if RequestMsg(protocol.Serialize(&resquestMsg)) {
		JobMutex.Lock()
		JobHandlers[resquestMsg.MsgNo] = func(body []byte) error {
			var steamResponse protocol.MsgRemoteDataResponse
			protocol.UnSerialize(body, &steamResponse)
			if steamResponse.CommonRetVal.Success {
				var sysAd user.SysAd
				json.Unmarshal(steamResponse.Data, &sysAd)

				if user.SettingNewAd(sysAd) {
					//Nofity for updates
					NofityNewSysAd()
				}
			}
			return nil
		}
		JobMutex.Unlock()
	}
}

func initConn() {
	{
		nowPath, ok := settingSteamInstallPath(user.GetUserData().SteamPath)
		settingI18n(user.GetUserData().I18n)

		if ok.Success {
			if nowPath != "" && strings.Contains(nowPath, ":") {
				user.SettingSteamPath(nowPath)
			} else {
				log.Println("[Warn]: not install steam")
				go func() {
					if !NofityAlertMsg(Text("Not_found_the_installation_path_for_Steam"), 2000) {
						lcl.Application.MessageBox(Text("Not_found_the_installation_path_for_Steam"), Text("Error"), win.MB_ICONERROR|win.MB_TOPMOST)
					}
				}()
			}
		}

		settingSteamClearCacheOnStart(user.GetUserData().SteamClearCacheOnStart == "true")

		var ids []uint32
		for _, importApp := range user.GetUserData().ImportApps {
			ids = append(ids, importApp.AppId)
		}
		if len(ids) > 0 {
			InitAppIds(ids...)
		}
	}
	NofityKitNetOK()

}

func handshake() (bool, error) {
	var resquest protocol.BaseMsg
	resquest.Code = protocol.TMsg_HelloRequest
	RequestMsg(protocol.Serialize(&resquest))

	messageType, message, err := connServer.ReadMessage()
	if err != nil {
		return false, err
	}
	if websocket.BinaryMessage != messageType {
		return false, errors.New("start protocol binary wrong ")
	}

	// Decrypt data using a private key
	data, err := rsa.DecryptPKCS1v15(rand.Reader, rsaPivateKey, message)
	if err != nil {
		log.Println("[Error]: decrypting message:", err)
		return false, errors.New("start protocol key unmatch ")
	}

	code, _, bytes := protocol.GetCodeAndData(data)

	if code != protocol.TMsg_HelloResponse {
		return false, errors.New("start protocol wrong ")
	}
	var response protocol.MsgHelloResponse
	protocol.UnSerialize(bytes, &response)
	aesKey = response.Key
	return true, nil
}

func ReciveMsg(message []byte) error {
	ciph, _ := aes.NewCipher([]byte(aesKey))
	data := util.SymmetricDecrypt(ciph, message)

	code, msgNo, bytes := protocol.GetCodeAndData(data)

	call, ok := JobHandlers[msgNo]
	if ok {
		JobMutex.Lock()
		delete(JobHandlers, msgNo)
		JobMutex.Unlock()
		go call(bytes)
	}

	switch code {
	case protocol.TMsg_ApplicationStatusResponse:
		{
			var response protocol.MsgApplicationStatusResponse
			protocol.UnSerialize(bytes, &response)

			ApplicationStatus = response.ApplicationStatus

			NofityApplicationStatusUpdate()
		}
	case protocol.TMsg_NotifyTray:
		{
			var response protocol.NotifyTray
			protocol.UnSerialize(bytes, &response)

			NofityTrayMsg(response)
			return nil
		}
	case protocol.TMsg_NotifyMsg:
		{
			var response protocol.NotifyMsg
			protocol.UnSerialize(bytes, &response)

			NofityMsg(response)
			return nil
		}
	case protocol.TMsg_Unknow:
		log.Printf("[Warn]: msgNo:%d unknow version \r\n", msgNo)
	}

	return nil
}

func RequestMsg(msg []byte) bool {
	if connServer == nil {
		log.Println("[Warn]: RequestMsg Conn server nil")
		return false
	}
	lockForWebsocketWriter.Lock()
	defer lockForWebsocketWriter.Unlock()
	muConnServer.Lock()
	defer muConnServer.Unlock()

	if connServer == nil {
		log.Println("[Warn]:Double check RequestMsg Conn server nil")
		return false
	}
	if err := connServer.WriteMessage(websocket.BinaryMessage, msg); err != nil {
		log.Println("[Error]: send msg fail:", err)
		return false
	}
	return true
}

func RequestHttp(uriPath string) string {
	url := "https://127.0.0.1" + uriPath
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
	}

	client := &http.Client{
		Transport: tr,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Println("Error creating request:", err)
		return ""
	}

	req.Header.Set("User-Agent", "UA-steamClient-hail:api/1.0.0")

	resp, err := client.Do(req)
	if err != nil {
		log.Println("Error sending request:", err)
		return ""
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("[Error]:  reading response:", err)
		return ""
	}

	return string(body)
}
