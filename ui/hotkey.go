package ui

import (
	"github.com/MakeNowJust/hotkey"
	"log"
)

func initHotKey() {
	hkey := hotkey.New()
	_, err := hkey.Register(hotkey.Ctrl+hotkey.Alt, 'U', func() {
		log.Println("Push Ctrl+U")
	})
	if err != nil {
		log.Println("[Error] reguster HotKey [Ctrl+Alt+U] fail", err)
		return
	}
}
