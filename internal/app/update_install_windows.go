//go:build windows

package app

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// installUpdatePackage starts a detached command that waits for this process
// to exit, runs the downloaded installer silently, then opens the new app.
func installUpdatePackage(download string, beforeReplace func()) error {
	if filepath.Ext(download) != ".exe" {
		return fmt.Errorf("unexpected update package %q", filepath.Base(download))
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if beforeReplace != nil {
		beforeReplace()
	}
	dir := filepath.Dir(exe)
	script := filepath.Join(os.TempDir(), fmt.Sprintf("gosthy-update-%d.cmd", os.Getpid()))
	content := fmt.Sprintf(`@echo off
ping -n 4 127.0.0.1 >nul
start "" /wait "%s" /S /D=%s
if exist "%s" start "" "%s"
del "%%~f0"
`, download, dir, exe, exe)
	if err := os.WriteFile(script, []byte(content), 0o600); err != nil {
		return err
	}
	cmd := exec.Command("cmd.exe", "/c", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008 | 0x00000200} // detached, new group
	if err := cmd.Start(); err != nil {
		return err
	}
	return nil
}
