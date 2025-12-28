package ui

import (
	"bytes"
	"encoding/hex"
	"github.com/lxn/win"
	"gui/util"
	"log"
	"path/filepath"
	"syscall"
)

func RunUI() {

	win.CoInitializeEx(nil, win.COINIT_APARTMENTTHREADED)
	defer win.CoUninitialize()
	initFont()
	go initProcessMsg()
	go initHotKey()

	syscall.MustLoadDLL(filepath.Join(util.GetCurRunDir(), GameHelperDll))
	initMainCef()
}

var exeIconByte []byte

func initFont() {
}

func GetExeIcon() ([]byte, error) {
	if exeIconByte == nil {
		mainIcoBytes, err := util.GetExeResource(ExeIconResId + 1)
		if err != nil {
			log.Println("[Error]: load ico error", err)
			return nil, err
		}

		icoMagic, err := hex.DecodeString("000001000400404000000100200028400000460000002020000001002000281000006E40000018180000010020002809000096500000101000000100200028040000BE590000")
		//00000100010080800000010020002808010016000000
		//icon group 000001000400404000000100200028400000460000002020000001002000281000006E40000018180000010020002809000096500000101000000100200028040000BE590000
		icoBuffer := bytes.NewBuffer(icoMagic)
		icoBuffer.Write(mainIcoBytes)
		exeIconByte = icoBuffer.Bytes()
	}

	return exeIconByte, nil
}
