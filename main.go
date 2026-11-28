package main

import (
	_ "embed"

	_ "github.com/whisp-r/squeezer/rsrc"

	"flag"
	"os"
	"runtime"
	"strings"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"

	"github.com/gen2brain/beeep"
)

var (
	uninstall = flag.Bool("uninstall", false, "Uninstall Squeezer")
)

func popupInformation(text string) {
	ui.NewMain(ui.OptsMain().
		Title("Squeezer").
		Size(ui.Dpi(1, 1)),
	).Hwnd().MessageBox(text, "Squeezer", co.MB_ICONINFORMATION)
}

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	beeep.AppName = "Squeezer"

	flag.Parse()
	args := flag.Args()

	switch {
	case *uninstall:
		doUninstall()
		return

	default:
		ipc := NewIPC()

		if ipc.TryBecomePrimary() {
			if !isDev() {
				go func() {
					if err := installIfNeeded(); err != nil {
						popupInformation(err.Error())
					}
				}()
			}

			mainWindow := NewMainWindow()

			mainWindow.Events(ipc)
			mainWindow.main.RunAsMain()
		} else {
			if len(args) > 0 {
				ipc.Send(args)
			} else {
				popupInformation("Squeezer is already running")
			}
		}

	}
}

func isDev() bool {
	self, err := os.Executable()
	if err != nil {
		return false
	}
	return strings.Contains(self, "go-build")
}
