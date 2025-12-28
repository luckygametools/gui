package ui

import (
	"github.com/energye/energy/v2/cef"
	"github.com/energye/energy/v2/consts"
	"github.com/energye/golcl/lcl"
	"github.com/lxn/win"
	"gui/util"
	"sync"
)

var dialogMap sync.Map

func ShowWebDialog(title string, width, height int, url string) {
	cefWindow, ok := dialogMap.Load(url)
	if ok {
		d := cefWindow.(cef.IBrowserWindow)
		util.WindowTop(win.HWND(d.Handle()))
		return
	}

	cef.BrowserWindow.MainWindow().RunOnMainThread(func() {
		wp := cef.NewWindowProperty()
		wp.Url = url
		wp.Title = title
		wp.IconFS = "main.ico"
		wp.EnableHideCaption = false // 无标题窗口
		wp.EnableClose = true
		wp.EnableMaximize = false
		wp.EnableMinimize = false
		wp.AlwaysOnTop = true

		config := cef.NewChromiumConfig()
		config.SetEnableMenu(false)        //Disable right-click menu
		config.SetEnableWindowPopup(false) //Disable pop-up windows
		config.SetEnableDevTools(isDebug)
		newWindow := cef.NewBrowserWindow(config, wp, nil)
		newWindow.SetWidth(int32(width))
		newWindow.SetHeight(int32(height))
		//Enable AllDefaultEvent to enable all default implementation events
		//If not enabled, all events need to be controlled and implemented by yourself, and most functions cannot be used
		newWindow.EnableAllDefaultEvent()
		newWindow.Show()
		dialogMap.Store(url, newWindow)

		newWindow.Chromium().SetOnClose(func(sender lcl.IObject, browser *cef.ICefBrowser, aAction *consts.TCefCloseBrowserAction) {
			dialogMap.Delete(url)
		})
		newWindow.Chromium().SetOnLoadEnd(func(sender lcl.IObject, browser *cef.ICefBrowser, frame *cef.ICefFrame, httpStatusCode int32) {
			jsCode := `
                var style = document.createElement('style');
                style.innerHTML = '::-webkit-scrollbar {             width: 2px;         }  ::-webkit-scrollbar-thumb {             background-color: rgba(0, 0, 0, 0.2);             border-radius: 2px;             height: 10px;         }  -webkit-scrollbar-thumb:hover {             background-color: rgba(0, 0, 0, 0.8);             border-radius: 2px;             height: 10px;         }  ::-webkit-scrollbar-track {             background-color: rgba(200, 200, 200, 0.3);         }  -webkit-scrollbar-track:hover {             background-color: rgba(200, 200, 200, 0.8);         }';
                document.head.appendChild(style);
            `
			frame.ExecuteJavaScript(jsCode, frame.Url(), 0)
		})
		//util.WindowDisableChangeSize(win.HWND(newWindow.Handle()))
	})

}
