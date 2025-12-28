package ui

import (
	_ "embed"
	"github.com/lxn/win"
	"gui/util"
	"log"
)

var splashHwnd win.HWND

//go:embed image/chuanhang.gif
var imageCH []byte

func LaunchSplash() {
	if !Minimized {
		err := util.ShowSplashScreenWithData(imageCH, &splashHwnd)

		if err != nil {
			log.Println("[Error]: LaunchS error", err.Error())
		}
	}
}

func CloseSplash() {
	if splashHwnd != 0 {
		//win.SendMessage(splashHwnd, win.WM_SYSCOMMAND, win.SC_CLOSE, 0)
		//调用SendMessage时 ，win.GetMessage无法收到消息
		win.PostMessage(splashHwnd, win.WM_CLOSE, 0, 0)
	} else {
		log.Println("[Warn]: LaunchSp no exist")
	}
}
