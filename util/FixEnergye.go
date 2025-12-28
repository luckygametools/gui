package util

import (
	"github.com/energye/golcl/lcl/rtl/version"
	"log"
	"net"
	"os"
	"path/filepath"
)

var OSVersionBuild = 0

func FixEnergye(isMain bool) {
	ov := version.OSVersion
	if (ov.Major > 10) || (ov.Major == 10 && ov.Build >= 17063) {
		var MemoryNetwork = "unix"
		var memoryAddress = "energy.sock" //
		var ipcSock = filepath.Join(os.TempDir(), memoryAddress)

		if !isMain {
			if !FileExists(ipcSock) {
				OSVersionBuild = version.OSVersion.Build
				version.OSVersion.Build = 17063 - 1
			}
			return
		}

		os.Remove(ipcSock)

		unixAddr, err := net.ResolveUnixAddr(MemoryNetwork, ipcSock)
		if err != nil {
			log.Println("[Warn]: windows wsl for unix fail1", err)
			OSVersionBuild = version.OSVersion.Build
			version.OSVersion.Build = 17063 - 1
		} else {
			_, err := net.ListenUnix(MemoryNetwork, unixAddr)
			if err != nil {
				log.Println("[Warn]: windows wsl for unix fail2", err)
				OSVersionBuild = version.OSVersion.Build
				version.OSVersion.Build = 17063 - 1
			}
		}
	}
}
