package ui

import (
	"github.com/energye/energy/v2/cef"
	"github.com/energye/energy/v2/cef/ipc"
	"github.com/energye/golcl/lcl"
	"github.com/energye/golcl/lcl/types"
	"github.com/go-toast/toast"
	"github.com/lxn/win"
	"gui/protocol"
	"gui/util"
	"path/filepath"
)

var TRAY *cef.LCLTray

func lclTray() {
	browserWindow := cef.BrowserWindow.MainWindow()
	window := browserWindow.AsLCLBrowserWindow().BrowserWindow()
	newTray := window.NewTray()
	newTray.SetTitle(Text("GamePower"))
	newTray.SetHint(Text("Lucky Game tools ^v^"))
	newTray.SetIconFS("main.ico")
	// Tray icon event
	newTray.SetOnClick(func() {
		cef.BrowserWindow.MainWindow().Show()
		ipc.Emit("windowShowAndChoose")
		if !isWindowTop {
			NofityFocusApp(true)
			util.WindowTop(win.HWND(cef.BrowserWindow.MainWindow().Handle()))
		}
	})
	newTray.SetOnDblClick(func() {
		//fmt.Println("dclick")
	})
	TRAY = newTray.AsLCLTray()

	TRAY.AddMenuItem(Text("Main"), func(sender lcl.IObject) {
		cef.BrowserWindow.MainWindow().Show()
		if !isWindowTop {
			util.WindowTop(win.HWND(cef.BrowserWindow.MainWindow().Handle()))
		}
	})
	TRAY.AddMenuItem(Text("Guide"), func(sender lcl.IObject) {
		ShowWebDialog(Text("GamePowerGuide"), 888, 666, GamePowerGuideUrl)
	})

	// --
	TRAY.AddMenuItem("-", nil)
	TRAY.AddMenuItem(Text("Flush"), func(sender lcl.IObject) {
		cef.BrowserWindow.MainWindow().Show()
		if !isWindowTop {
			util.WindowTop(win.HWND(cef.BrowserWindow.MainWindow().Handle()))
		}
		go FlushWebView()
	})
	TRAY.AddMenuItem(Text("Quit"), func(s lcl.IObject) {
		ExitApp()
	})
	TRAY.Show()
}

func FlushTray() {
	TRAY.TrayMenu().Items().Items(0).SetCaption(Text("Main"))
	TRAY.TrayMenu().Items().Items(1).SetCaption(Text("Guide"))
	TRAY.TrayMenu().Items().Items(3).SetCaption(Text("Flush"))
	TRAY.TrayMenu().Items().Items(4).SetCaption(Text("Quit"))
}

func NofityTrayMsg(response protocol.NotifyTray) {
	NofityAlertMsg(response.Title+"👉🏻"+response.Note+"", 8000)

	if util.IsWindows10OrAbove() {
		notification := toast.Notification{
			AppID:    "Lucky Game Tools",
			Title:    response.Title + "👇",
			Message:  response.Note,
			Duration: toast.Short,
			Actions: []toast.Action{
				{"protocol", Text(response.OpenUrlTitle), filepath.Dir(response.OpenUrl)},
			},
		}

		notification.Push()
	} else {
		var lclTrayNotice = TRAY.AsLCLTray().TrayIcon()

		lclTrayNotice.SetBalloonTitle(response.Title + "👇")
		lclTrayNotice.SetBalloonHint(response.Note)
		lclTrayNotice.SetBalloonTimeout(response.Duration)
		lclTrayNotice.SetAnimateInterval(uint32(response.Duration))
		lclTrayNotice.SetBalloonFlags(types.BfInfo)
		lclTrayNotice.ShowBalloonHint()
	}
}
