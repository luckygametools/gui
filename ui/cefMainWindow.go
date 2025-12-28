package ui

import (
	"embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"github.com/energye/energy/v2/cef"
	"github.com/energye/energy/v2/cef/exception"
	"github.com/energye/energy/v2/consts"
	"github.com/energye/golcl/energy/emfs"
	"github.com/energye/golcl/lcl"
	"github.com/energye/golcl/lcl/types"
	"github.com/lxn/win"
	"gui/protocol"
	"gui/user"
	"gui/util"
	"io"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"
	"time"
	"unsafe"
)

//go:embed front
var resources embed.FS

var isWindowTop = false

func initMainCef() {
	cef.GlobalInit(nil, resources)
	util.FixEnergye(true)

	screenDPI := float32(cef.GetScreenDPI())

	log.Println("[Info]：now DPI:", screenDPI, util.XScreen)

	app := cef.NewApplication()

	rootCache := filepath.Join(consts.ExeDir, "webcache")

	app.SetRootCache(rootCache)
	app.SetCache(filepath.Join(rootCache, "cache"))
	app.SetEnableGPU(false)
	app.SetCheckCEFFiles(false)
	app.SetNetLogEnabled(false)
	app.SetIgnoreCertificateErrors(true)

	app.SetOnBeforeChildProcessLaunch(func(commandLine *cef.ICefCommandLine) {
		commandLine.AppendSwitch("--disable-gpu")
		commandLine.AppendSwitch("--disable-gpu-compositing")

		//commandLine.AppendSwitch("enable-webgl")
		//commandLine.AppendSwitch("enable-accelerated-2d-canvas")

		commandLine.AppendSwitch("off-screen-rendering-enabled")
		//commandLine.AppendSwitch("enable-begin-frame-scheduling")

		commandLine.AppendSwitch("disable-background-timer-throttling") // Disable background timer restrictions
		commandLine.AppendSwitch("disable-renderer-backgrounding")      // Disable renderer background rendering
		//commandLine.AppendSwitch("enable-gpu-rasterization")            // Enable GPU rasterization
		commandLine.AppendSwitch("disable-accelerated-video-decode")
		commandLine.AppendSwitch("disable-software-rasterizer")
	})

	exception.SetOnException(func(message string) {
		log.Println("[fatal]: cef On Exception", message)
	})

	lcl.Application.SetIconResId(ExeIconResId)

	width := int32(screenDPI / 100.00 * 1280)
	height := int32(screenDPI/100.00*768 - 100)
	if util.XScreen-int32(screenDPI/100.00*1280) > 800 {
		width = width + 800
		height = height + 400
	} else if util.XScreen-int32(screenDPI/100.00*1280) > 600 {
		width = width + 600
		height = height + 300
	} else if util.XScreen-int32(screenDPI/100.00*1280) > 300 {
		width = width + 300
		height = height + 200
	}

	cef.BrowserWindow.Config.Url = "http://lucky.game.tools/index.html" // Set as default
	cef.BrowserWindow.Config.LocalResource(cef.LocalLoadConfig{
		Scheme:     "http",
		Domain:     "lucky.game.tools",
		ResRootDir: "front",   // The resource storage directory. When FS is not empty, it is the built-in resource directory name. When empty, it is the current file execution directory. The beginning of @/to/path @ indicates the start of the current directory
		FS:         resources, //The location of static resources embed.FS
	}.Build())
	cef.BrowserWindow.Config.AlwaysOnTop = true
	cef.BrowserWindow.Config.EnableHideCaption = true
	cef.BrowserWindow.Config.EnableResize = true
	//cef.BrowserWindow.Config.EnableDragFile = true
	cef.BrowserWindow.Config.EnableClose = false
	cef.BrowserWindow.Config.Title = "Lucky Game Tools :)"
	cef.BrowserWindow.Config.Width = width   //util.XScreen * 3 / 5
	cef.BrowserWindow.Config.Height = height //util.YScreen * 3 / 5
	cef.BrowserWindow.Config.MinWidth = types.TConstraintSize(screenDPI / 100.00 * 1280)
	cef.BrowserWindow.Config.MinHeight = types.TConstraintSize(screenDPI/100.00*768 - 200)
	cef.BrowserWindow.Config.IconFS = "main.ico"
	cef.BrowserWindow.Config.WindowInitState = types.WsMinimized

	chromiumConfig := cef.BrowserWindow.Config.ChromiumConfig()
	chromiumConfig.SetEnableMenu(false)        //Disable right-click menu
	chromiumConfig.SetEnableWindowPopup(false) //Disable pop-up windows
	chromiumConfig.SetEnableDevTools(isDebug)

	cef.BrowserWindow.SetBrowserInit(func(event *cef.BrowserEvent, window cef.IBrowserWindow) {
		window.AsLCLBrowserWindow().SetRoundRectRgn(32)
		window.EnableAllDefaultEvent()
		bw := window.AsLCLBrowserWindow().BrowserWindow()

		win.ChangeWindowMessageFilterEx(win.HWND(window.Handle()), win.WM_DROPFILES, win.MSGFLT_ALLOW, nil)

		bw.SetOnWndProc(func(msg *types.TMessage) {
			switch msg.Msg {
			case win.WM_ACTIVATE:

				if msg.WParam == 1 || msg.WParam == 2 || util.IsForegroundWindow(win.HWND(window.Handle())) {
					/*if IsDev {
						println("focus yes")
					}*/
					NofityFocusApp(true) // Window gains focus
				} else {
					/*if IsDev {
						println("focus no")
					}*/
					NofityFocusApp(false) // Window loses focus
				}
			}
		})

		bw.SetOnClose(func(sender lcl.IObject, action *types.TCloseAction) bool {
			*action = types.CaHide //Hide Window
			return BlockClose      //Skip default events, if you want to close the window, return false here
		})
		bw.SetOnCloseQuery(func(sender lcl.IObject, canClose *bool) bool {

			return BlockClose //Skip default events, if you want to close the window, return false here
		})

		/*none of them are useful
		cef.CefColorSetARGB(0, 0, 0, 255)
		window.AsLCLBrowserWindow().BrowserWindow().SetColor(colors.ClBlack)
		window.ChromiumBrowser().Chromium().Options().SetBackgroundColor(colors.ClBlack)
		window.AsLCLBrowserWindow().Chromium().Options().SetBackgroundColor(colors.ClBlack)
		app.SetBackgroundColor(colors.ClBlack)*/
		//util.WindowTransparent(win.HWND(window.Handle()))

		// Create a response filter in the On∝sourceResponseFilter function based on the URL to be filtered
		var createFilter = func() *cef.ICefResponseFilter {
			var filter = cef.ResponseFilterRef.New()
			// Initialize the filter and return false by default
			filter.InitFilter(func() bool {
				return true
			})
			filter.Filter(func(dataIn uintptr, dataInSize uint32, dataInRead *uint32, dataOut uintptr, dataOutSize uint32, dataOutWritten *uint32) (status consts.TCefResponseFilterStatus) {
				status = consts.RESPONSE_FILTER_DONE
				//The default value for status is ResponNSE.FILTER-DONE, which stops filtering
				// dataIn, Input stream content, content pointer address, 0 indicates nil, can read content
				// dataOut, Output stream, if the filter is effective, we need to return the content through this parameter. When 0, it means nil,
				//This function may be called multiple times
				if dataIn != 0 {
					//Read the content of the input stream
					//Create a buffer of dataInSize size
					var contentBuf = make([]byte, dataInSize)
					var i uint32 = 0 // Use i to represent the next byte pointer
					for i < dataInSize {
						contentBuf[i] = *(*byte)(unsafe.Pointer(dataIn + uintptr(i)))
						i = i + 1
					}
					*dataInRead = dataInSize
					//fmt.Println("content:", string(contentBuf))

					html := buildHtmlIndex(string(contentBuf))

					newContentBuf := []byte(html)
					i = 0
					for i < uint32(len(newContentBuf)) {
						*(*byte)(unsafe.Pointer(dataOut + uintptr(i))) = newContentBuf[i]
						i = i + 1
					}
					*dataOutWritten = i

					// If we still have more content to return, we must return ResponNSE.FILTER-NEED_MOREDATA here
					//status = consts.RESPONSE_FILTER_NEED_MORE_DATA
				}
				return
			})
			return filter
		}
		window.Chromium().SetOnGetResourceResponseFilter(func(sender lcl.IObject, browser *cef.ICefBrowser, frame *cef.ICefFrame, request *cef.ICefRequest, response *cef.ICefResponse) (responseFilter *cef.ICefResponseFilter) {
			uri, _ := url.Parse(request.URL())
			if uri.Path == "/index.html" || uri.Path == "/js/app.js" || uri.Path == "/js/game.js" || uri.Path == "/js/mod.js" || uri.Path == "/js/setting.js" || uri.Path == "/js/toolbox.js" || uri.Path == "/js/notice.js" {
				return createFilter()
			}
			return nil
		})
		window.Chromium().SetOnLoadEnd(func(sender lcl.IObject, browser *cef.ICefBrowser, frame *cef.ICefFrame, httpStatusCode int32) {
			isWindowTop = false
			win.SetWindowPos(win.HWND(window.Handle()), win.HWND_NOTOPMOST, 0, 0, 0, 0, win.SWP_NOMOVE|win.SWP_NOSIZE)
			//disable user select
			var jsCode = `document.documentElement.style.userSelect = 'none';`
			frame.ExecuteJavaScript(jsCode, "", 0)

			if !Minimized {
				time.Sleep(time.Millisecond * 500)
				win.ShowWindow(win.HWND(window.Handle()), win.SW_SHOWNORMAL)
				time.Sleep(time.Millisecond * 500)
				CloseSplash()
			}

		})

		window.Chromium().SetOnLoadStart(func(sender lcl.IObject, browser *cef.ICefBrowser, frame *cef.ICefFrame, transitionType consts.TCefTransitionType) {
			if Minimized {
				win.ShowWindow(win.HWND(window.Handle()), win.SW_HIDE)
			}
		})

		event.SetOnDragEnter(func(sender lcl.IObject, browser *cef.ICefBrowser, dragData *cef.ICefDragData, mask consts.TCefDragOperations, window cef.IBrowserWindow, result *bool) {
			if mask&consts.DRAG_OPERATION_LINK == consts.DRAG_OPERATION_LINK {
				if dragData.IsFile() {
					importFilePath := dragData.GetFileName()
					if importFilePath == "" && len(dragData.GetFileNames()) != 0 {
						importFilePath = dragData.GetFileNames()[0]
					}
					if importFilePath != "" {
						log.Printf("[info]:drag in file %s \r\n", importFilePath)

						file, err := os.Open(importFilePath)
						if err != nil {
							NofityAlertMsg(Text("Open Drag file error")+":"+err.Error(), 2000)
							return
						}
						defer file.Close()

						buf := make([]byte, 18)
						_, err = io.ReadFull(file, buf)
						if err != nil {
							NofityAlertMsg(Text("Drag file not luckygametools Export file"), 2000)
							return
						}

						if string(buf[0:14]) != "luckygametools" {
							NofityAlertMsg(Text("Drag file not luckygametools Export file"), 2000)
							return
						}

						appid := binary.BigEndian.Uint32(buf[14:])

						log.Printf("[info]:import appid:%d \r\n", appid)

						appidStr := strconv.Itoa(int(appid))
						NofityShowMsg(Text("Importing Game Appid")+":"+appidStr, 5000)
						go func() {
							var resquestMsg protocol.MsgSteamImportRequest
							resquestMsg.Code = protocol.TMsg_SteamImportRequest
							resquestMsg.Path = importFilePath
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
									if response.CommonRetVal.Success {
										log.Println("[info]:Drag file Import game success:", appid)
										user.ImportAppAndSave(true, appid)

										infos := QueryAppInfos(appid)

										marshal, _ := json.Marshal(infos[0])

										cef.BrowserWindow.MainWindow().Chromium().ExecuteJavaScript("gameMap.set("+appidStr+",eval("+string(marshal)+"))"+";"+
											"importLeft(gameMap.get("+appidStr+"), new Date().getTime(),true)", "", 0)

									} else {
										NofityAlertMsg(Text("Drag file Import game fail")+":"+Text(response.CommonRetVal.Reason), 2000)
									}
								case <-time.After(188 * time.Second):
									NofityAlertMsg(Text("timeout"), 2000)
								}
							}
						}()
					}
				}
				*result = false
			} else {
				*result = true
			}
		})

		bindJS()
		lclTray()
	})

	cef.Run(app)
}

func buildHtmlIndex(orginHtml string) string {
	tmpl := template.Must(template.New("index").Parse(orginHtml))

	var sb strings.Builder
	err := tmpl.Execute(&sb, tmplMap())
	if err != nil {
		log.Println("[Error] Html Index template Parse error", err)
		return orginHtml
	}

	return sb.String()
}

func FlushWebView() {
	if isDebug {
		indexHtmlFile, err := os.ReadFile(".\\ui\\front\\index.html")
		if err != nil {
			println("[Error]:FlushWebView read .\\ui\\front\\index.html", err.Error())
			return
		}
		appJsFile, err := os.ReadFile(".\\ui\\front\\js\\app.js")
		if err != nil {
			println("[Error]:FlushWebView read .\\ui\\front\\js\\app.js", err.Error())
			return
		}
		gameJsFile, err := os.ReadFile(".\\ui\\front\\js\\game.js")
		if err != nil {
			println("[Error]:FlushWebView read .\\ui\\front\\js\\game.js", err.Error())
			return
		}
		speedJsFile, err := os.ReadFile(".\\ui\\front\\js\\speed.js")
		if err != nil {
			println("[Error]:FlushWebView read .\\ui\\front\\js\\speed.js", err.Error())
			return
		}

		modJsFile, err := os.ReadFile(".\\ui\\front\\js\\mod.js")
		if err != nil {
			println("[Error]:FlushWebView read .\\ui\\front\\js\\mod.js", err.Error())
			return
		}

		toolboxJsFile, err := os.ReadFile(".\\ui\\front\\js\\toolbox.js")
		if err != nil {
			println("[Error]:FlushWebView read .\\ui\\front\\js\\toolbox.js", err.Error())
			return
		}

		noticeJsFile, err := os.ReadFile(".\\ui\\front\\js\\notice.js")
		if err != nil {
			println("[Error]:FlushWebView read .\\ui\\front\\js\\notice.js", err.Error())
			return
		}

		settingJsFile, err := os.ReadFile(".\\ui\\front\\js\\setting.js")
		if err != nil {
			println("[Error]:FlushWebView read .\\ui\\front\\js\\setting.js", err.Error())
			return
		}
		tailwindcssJsFile, err := os.ReadFile(".\\ui\\front\\js\\tailwindcss.js")
		if err != nil {
			println("[Error]:FlushWebView read .\\ui\\front\\js\\tailwindcss.js", err.Error())
			return
		}

		var newHtml = string(indexHtmlFile)
		html := buildHtml(newHtml, string(appJsFile), string(gameJsFile), string(speedJsFile), string(modJsFile), string(toolboxJsFile), string(noticeJsFile), string(settingJsFile), string(tailwindcssJsFile))
		cef.BrowserWindow.MainWindow().Chromium().LoadHtml(html)
	} else {
		cef.BrowserWindow.MainWindow().Chromium().Reload()
	}
}

func buildHtml(orginHtml, appJs, gameJs, speedJs, modJs, toolboxJs, noticeJsFile, settingJs, tailwindcssJs string) string {
	replace := strings.Replace(orginHtml, "<script src=\"js/tailwindcss.js\"></script>", "<script>"+string(tailwindcssJs)+"</script>", 1)
	replace = strings.Replace(replace, "<script src=\"js/app.js\"></script>", "<script>"+string(appJs)+"</script>", 1)
	replace = strings.Replace(replace, "<script src=\"js/speed.js\"></script>", "<script>"+string(speedJs)+"</script>", 1)
	replace = strings.Replace(replace, "<script src=\"js/game.js\"></script>", "<script>"+string(gameJs)+"</script>", 1)
	replace = strings.Replace(replace, "<script src=\"js/mod.js\"></script>", "<script>"+string(modJs)+"</script>", 1)
	replace = strings.Replace(replace, "<script src=\"js/setting.js\"></script>", "<script>"+string(settingJs)+"</script>", 1)
	replace = strings.Replace(replace, "<script src=\"js/toolbox.js\"></script>", "<script>"+string(toolboxJs)+"</script>", 1)
	replace = strings.Replace(replace, "<script src=\"js/notice.js\"></script>", "<script>"+string(noticeJsFile)+"</script>", 1)

	icon, _ := GetExeIcon()
	iconBase64 := base64.RawStdEncoding.EncodeToString(icon)

	bgImageFile, _ := emfs.GetResources("front/bg.jpg")
	bgImageBase64 := base64.RawStdEncoding.EncodeToString(bgImageFile)

	replace = strings.Replace(replace, "main.ico", "data:image/x-icon;base64,"+iconBase64, 1)
	replace = strings.Replace(replace, "bg.jpg", "data:image/jpg;base64,"+bgImageBase64, 1)

	tmpl := template.Must(template.New("index").Parse(replace))

	var sb strings.Builder
	err := tmpl.Execute(&sb, tmplMap())
	if err != nil {
		log.Println("[Error] Html template Parse error", err)
		return replace
		//return orginHtml
	}

	return sb.String()
}

func tmplMap() map[string]string {
	lMap := GetLocaleMap()

	selectVal := ""
	langs := GetLocaleLangs()

	for _, lang := range langs {
		selectVal += "<option value=\"" + GetLocaleLangsCode(lang) + "\">" + lang + "</option>"
	}

	lMap["LanguageMap"] = selectVal

	return lMap
}
