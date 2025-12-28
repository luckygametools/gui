package main

import (
	"bytes"
	"errors"
	"flag"
	"github.com/energye/energy/v2/cef"
	"github.com/energye/energy/v2/cef/ipc"
	"github.com/energye/energy/v2/cef/ipc/context"
	"github.com/energye/energy/v2/cef/process"
	"github.com/energye/golcl/lcl"
	"github.com/energye/golcl/lcl/win"
	"golang.org/x/sys/windows"
	"gui/ui"
	"gui/user"
	"gui/util"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

/*
*

安装

	gcc   https://github.com/niXman/mingw-builds-binaries/releases
	go install mvdan.cc/garble@latest  | go install github.com/burrowers/garble@laster
	go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest

	https://github.com/upx/upx

生成ico syso文件: go generate
构建：
1: set GOARCH=386  |  go e nv -w GOARCH=386  go env -w CGO_ENABLED=1   go env -w GOPROXY=https://goproxy.cn
1.1: 修改版本信息 编译文件 versioninfo.json
1.2: go generate
*/

//go:generate goversioninfo -icon=main.ico -manifest=main.manifest -64 -o main.syso

func main() {

	// Process type retrieval
	// Distinguish by command-line parameter type
	//process.Args.Print()
	if process.Args.ProcessType() != process.PT_MAIN {
		syscall.MustLoadDLL(filepath.Join(util.GetCurRunDir(), ui.GameHelperDll))

		//Global configuration initialization
		cef.GlobalInit(nil, nil)
		util.FixEnergye(false)
		//创建Cef应用
		application := cef.NewApplication()
		//The rendering process listens for IPC events
		helperLisIPC()
		//Start sub process
		application.StartSubProcess()
		application.Free()
		return
	}

	//Initialize startup parameters
	var isUpdate bool
	var isInstall bool
	var language string
	flag.BoolVar(&ui.Minimized, "minimized", false, "")
	flag.BoolVar(&isUpdate, "isUpdate", false, "")
	flag.BoolVar(&isInstall, "isInstall", false, "")
	flag.StringVar(&language, "language", "", "")
	flag.Parse()

	//Initialization log
	var logFile *os.File
	log.SetFlags(log.Lmicroseconds | log.Ldate)
	logsDir := filepath.Join(util.GetMyAppdataFolder(), "logs")
	os.Mkdir(logsDir, os.ModePerm)

	logFileName := filepath.Join(logsDir, "GamePowerGui"+time.Now().Format(time.DateOnly))
	if isUpdate {
		logFileName += "-update"
	}
	logFileName += ".log"

	logFile, _ = os.OpenFile(logFileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, os.ModePerm)
	log.SetOutput(logFile)
	defer logFile.Close()
	//Global exception handling
	defer exit()

	if isUpdate {
		doUpdate()
		return
	}

	handle, err := util.CreateMutex("Game_Power_Gui", true)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		log.Println("[Warn]: Another gui instance is already running.")
		return
	}
	ui.InitPort()
	defer windows.ReleaseMutex(handle)
	defer windows.CloseHandle(handle)
	user.InitUserData(language, isInstall)
	if !ui.Minimized {
		ui.Minimized = user.GetUserData().StartMinimized
	}

	go ui.LaunchSplash()

	//ready work gagaga
	if goUpdate() {
		log.Println("[Info]: gui auto update quit wait 500ms  ")
		time.Sleep(time.Millisecond * 500)
		return
	}

	ui.InitI18n(user.GetUserData().I18n)

	go runKitExe()

	err = util.StartShutdownWatcher(func(event util.EventType) {
		switch event {
		case util.EventQueryEndSession:
			log.Println("🟡 Shutdown Req")
			ui.ExitApp()
		case util.EventEndSession:
			log.Println("🔴 Shutdown ing...")
			ui.ExitApp()
		}
	})
	if err != nil {
		log.Println("[Warn]:Start Shutdown Watcher Fail", err)
	}

	time.Sleep(time.Second)
	ui.RunUI()

	log.Println("[info]: Finshed GUI.")
}

func runKitExe() {
	gamePowerExePath := filepath.Join(util.GetCurRunDir(), "GamePower.exe")
	if !util.FileExists(gamePowerExePath) {
		util.RecoverKitExe()
	}

	if !util.FileExists(gamePowerExePath) {
		gamePowerTmpExePath := filepath.Join(util.GetMyAppdataFolder(), "GamePower.tmp.exe")
		if !util.FileExists(gamePowerTmpExePath) {
			time.Sleep(time.Second * 2)
			log.Println("[ERROR]: Not Found GamePower.exe ")
			ui.NofityAlertMsg(ui.Text("Not Found GamePower.exe"), 20000)
			ui.ShowWebDialog(ui.Text("GamePowerGuide"), 888, 666, ui.GamePowerGuideUrl)
			lcl.Application.MessageBox(ui.Text("Not Found GamePower.exe"), ui.Text("Error"), win.MB_ICONERROR|win.MB_TOPMOST)
			return
		}

		gamePowerTmpExe, _ := os.ReadFile(gamePowerTmpExePath)
		err := os.WriteFile(gamePowerExePath, gamePowerTmpExe, os.ModePerm)
		if err != nil {
			time.Sleep(time.Second * 2)
			log.Println("[ERROR]: Not Found GamePower.exe")
			ui.NofityAlertMsg(ui.Text("Not Found GamePower.exe"), 20000)
			ui.ShowWebDialog(ui.Text("GamePowerGuide"), 888, 666, ui.GamePowerGuideUrl)
			lcl.Application.MessageBox(ui.Text("Not Found GamePower.exe"), ui.Text("Error"), win.MB_ICONERROR|win.MB_TOPMOST)
			return
		}
	}

	err, _ := util.CreateProcess(gamePowerExePath+" --proxyPort="+strconv.Itoa(ui.LocalPort), false)
	if err != nil {
		log.Println("[ERROR]: start run kit GamePower.exe ", err)

		util.RecoverKitExe()

		err, _ := util.CreateProcess(gamePowerExePath+" --proxyPort="+strconv.Itoa(ui.LocalPort), false)
		if err != nil {
			log.Println("[ERROR]: again start run kit GamePower.exe  ", err)
			time.Sleep(time.Second * 2)
			if !ui.NofityAlertMsg(ui.Text("Run GamePower.exe Error:")+err.Error(), 20000) {
				lcl.Application.MessageBox(ui.Text("Run GamePower.exe Error:")+err.Error(), ui.Text("Error"), win.MB_ICONERROR|win.MB_TOPMOST)
			}
		}
	}
}

func doUpdate() {
	log.Println("[Info]: gui auto update begin...")
	ppid := os.Getppid()
	log.Println("[Info]: gui ppid:", ppid)

	if ppid > 0 {
		pExePath, err := util.GetProcessPath(uint32(ppid))
		if err != nil {
			log.Println("[Error]: gui parent process fast quit..", err)
			return
		}

		for i := 0; i < 20; i++ {
			process, err := os.FindProcess(ppid)
			if err != nil || process == nil {
				log.Println("[Info]: gui parent has exit ")
				break
			}
			process.Release()
			time.Sleep(time.Millisecond * 150)
		}

		gamePowerExeCurFile, _ := os.ReadFile(util.GetCurRunPath())
		err = os.WriteFile(pExePath, gamePowerExeCurFile, os.ModePerm)
		if err != nil {
			log.Println("[Error]: gui auto update WriteFile exe file ", err)
			return
		}
		err, _ = util.CreateProcess(pExePath, false)

		if err != nil {
			log.Println("[Error]: gui auto update Start exe ", err)
			return
		} else {
			log.Println("[Info]: gui auto update Start exe")
		}
	}
	log.Println("[Info]: gui auto update end...")
}

func goUpdate() bool {
	myAppdataFolder := util.GetMyAppdataFolder()
	tmpExePath := filepath.Join(myAppdataFolder, "GamePowerGui.tmp.exe")
	gamePowerGuiExeFile, err := os.ReadFile(tmpExePath)
	if err != nil {
		log.Printf("[Error]: read gui tmp exe : %v\r\n", err)
		return false
	}

	gamePowerGuiExeCurFile, _ := os.ReadFile(util.GetCurRunPath())

	if gamePowerGuiExeCurFile == nil || !bytes.Equal(gamePowerGuiExeFile, gamePowerGuiExeCurFile) {
		cmd := exec.Command(tmpExePath, "--isUpdate=true")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP | windows.DETACHED_PROCESS}
		if err := cmd.Start(); err != nil {
			log.Printf("[Error]: starting the Gui update process: %v\n", err)
			return false
		}
		//cmd.Process.Release()
		log.Println("[Info]: Readly Gui auto Update")
		return true
	} else {
		return false
	}
}

func exit() {
	if err := recover(); err != nil {
		log.Println("[Error]: exit reason:", err)
	} else {
		log.Println("exit", windows.GetLastError())
	}
}

// The rendering process listens for IPC events
func helperLisIPC() {
	//Events monitored by the rendering process
	ipc.On("sub-process-on-event", func(context context.IContext) {
		log.Println("[Info]: sub-process-on-event")
		//Rendering process handler....
		context.Result("return val")
	})
}
