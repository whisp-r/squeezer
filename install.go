package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/gen2brain/beeep"
	"github.com/otiai10/copy"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/win"
	"github.com/rodrigocfd/windigo/x/winaut"

	"golang.org/x/sys/windows/registry"
)

// // INSTALLATION

func installIfNeeded() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	self = filepath.Clean(self)

	installDir := filepath.Join(os.Getenv("LOCALAPPDATA"), "Squeezer")
	canonical := filepath.Join(installDir, "squeezer.exe")

	if strings.EqualFold(self, canonical) {
		return nil // already running from install dir
	}
	if _, err := os.Stat(canonical); err == nil {
		return nil // already installed
	}

	if err := os.MkdirAll(installDir, 0755); err != nil {
		return err
	}

	// Atomic copy so a quick app close does not leave a half-written .exe
	tmpExe := canonical + ".tmp"
	if err := copy.Copy(self, tmpExe); err != nil {
		_ = os.Remove(tmpExe)
		return err
	}
	if err := os.Rename(tmpExe, canonical); err != nil {
		_ = os.Remove(tmpExe)
		return err
	}

	if err := createStartMenuShortcut(); err != nil {
		return err
	}

	key, _, err := registry.CreateKey(
		registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Uninstall\Squeezer`,
		registry.SET_VALUE,
	)
	if err != nil {
		return err
	}
	defer key.Close()

	_ = key.SetStringValue("DisplayName", "Squeezer")
	_ = key.SetStringValue("DisplayVersion", "0.1.0")
	_ = key.SetStringValue("Publisher", "whisp-r")
	_ = key.SetStringValue("InstallLocation", installDir)
	_ = key.SetStringValue("DisplayIcon", canonical)
	_ = key.SetStringValue("UninstallString", `"`+canonical+`" --uninstall`)
	_ = key.SetDWordValue("NoModify", 1)
	_ = key.SetDWordValue("NoRepair", 1)

	return nil
}

func doUninstall() {
	unregisterContextMenu()

	_ = os.Remove(filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "Squeezer.lnk"))
	_ = registry.DeleteKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Uninstall\Squeezer`)

	self, _ := os.Executable()
	dir := filepath.Dir(self)

	// Kill any other running squeezer.exe + tools (excluding this PID)
	kill := exec.Command("taskkill",
		"/F", "/FI", fmt.Sprintf("PID ne %d", os.Getpid()),
		"/IM", "squeezer.exe",
		"/IM", "ffmpeg.exe",
		"/IM", "ffprobe.exe",
		"/IM", "exiftool.exe",
		"/IM", "caesiumclt.exe")
	kill.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = kill.Run()

	// Wait for this process to exit, then delete the install folder
	if strings.EqualFold(filepath.Base(dir), "Squeezer") {
		script := fmt.Sprintf(
			`Wait-Process -Id %d -ErrorAction SilentlyContinue;
			Start-Sleep -Milliseconds 500;
			Remove-Item -LiteralPath '%s' -Recurse -Force -ErrorAction SilentlyContinue`,
			os.Getpid(),
			strings.ReplaceAll(dir, "'", "''"),
		)
		cmd := exec.Command("powershell", "-NoProfile", "-Command", script)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		_ = cmd.Start()
	}

	_ = beeep.Notify("Uninstalled successfully", "", notifIcon)

	os.Exit(0)
}

func createStartMenuShortcut() error {
	exe := filepath.Join(os.Getenv("LOCALAPPDATA"), "Squeezer", "squeezer.exe")
	dir := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs")
	lnk := filepath.Join(dir, "Squeezer.lnk")

	// 1. Initialize COM (skip if your GUI thread already called CoInitializeEx)
	if _, err := win.CoInitializeEx(
		co.COINIT_APARTMENTTHREADED | co.COINIT_DISABLE_OLE1DDE,
	); err != nil {
		return err
	}
	defer win.CoUninitialize()

	rel := win.NewOleReleaser()
	defer rel.Release()

	// 2. Instantiate WScript.Shell
	clsId, err := win.CLSIDFromProgID("WScript.Shell")
	if err != nil {
		return err
	}

	var shell *winaut.IDispatch
	if err := win.CoCreateInstance(
		rel, &clsId, nil, co.CLSCTX_INPROC_SERVER, &shell,
	); err != nil {
		return err
	}

	// 3. Create, configure, and save the shortcut
	shortcut, err := shell.InvokeMethodAsIDispatch(rel, "CreateShortcut", lnk)
	if err != nil {
		return err
	}

	if _, err := shortcut.InvokePut(rel, "TargetPath", exe); err != nil {
		return err
	}
	if _, err := shortcut.InvokePut(rel, "IconLocation", exe+",0"); err != nil {
		return err
	}
	if _, err := shortcut.InvokeMethod(rel, "Save"); err != nil {
		return err
	}

	return nil
}
