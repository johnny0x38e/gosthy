//go:build darwin

package app

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// appBundle returns the nearest .app ancestor of exe. A macOS bundle lays out
// its executable as Gosthy.app/Contents/MacOS/Gosthy.
func appBundle(exe string) (string, bool) {
	for dir := filepath.Dir(exe); ; dir = filepath.Dir(dir) {
		if strings.HasSuffix(dir, ".app") {
			return dir, true
		}
		if parent := filepath.Dir(dir); parent == dir {
			return "", false
		}
	}
}

// installUpdatePackage mounts the downloaded disk image, stages the new app
// bundle, calls beforeReplace to stop the session server, replaces the running
// bundle, and schedules the new bundle to open once this process exits.
func installUpdatePackage(download string, beforeReplace func()) error {
	if !strings.HasSuffix(strings.ToLower(download), ".dmg") {
		return fmt.Errorf("unexpected update package %q", filepath.Base(download))
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, linkErr := filepath.EvalSymlinks(exe); linkErr == nil {
		exe = resolved
	}
	bundle, ok := appBundle(exe)
	if !ok {
		return fmt.Errorf("Gosthy is not running from an app bundle: %s", exe)
	}
	mount, err := os.MkdirTemp("", "gosthy-update-")
	if err != nil {
		return err
	}
	defer func() {
		if err := os.RemoveAll(mount); err != nil {
			log.Printf("removing the update mount directory: %v", err)
		}
	}()
	if out, err := exec.Command("hdiutil", "attach", download, "-nobrowse", "-readonly", "-mountpoint", mount).
		CombinedOutput(); err != nil {
		return fmt.Errorf("mounting the update: %w: %s", err, strings.TrimSpace(string(out)))
	}
	defer func() {
		if out, err := exec.Command("hdiutil", "detach", mount, "-force").CombinedOutput(); err != nil {
			log.Printf("detaching the update image: %v: %s", err, strings.TrimSpace(string(out)))
		}
	}()
	source := filepath.Join(mount, "Gosthy.app")
	if st, err := os.Stat(source); err != nil || !st.IsDir() {
		return fmt.Errorf("the update has no Gosthy.app: %w", err)
	}
	staged := bundle + ".update"
	backup := bundle + ".old"
	if err := os.RemoveAll(staged); err != nil {
		return err
	}
	if err := os.RemoveAll(backup); err != nil {
		return err
	}
	if out, err := exec.Command("/usr/bin/ditto", source, staged).CombinedOutput(); err != nil {
		return fmt.Errorf("copying the update: %w: %s", err, strings.TrimSpace(string(out)))
	}
	if beforeReplace != nil {
		beforeReplace()
	}
	if err := os.Rename(bundle, backup); err != nil {
		return fmt.Errorf("moving the running app aside: %w", err)
	}
	if err := os.Rename(staged, bundle); err != nil {
		if rollbackErr := os.Rename(backup, bundle); rollbackErr != nil {
			log.Printf("restoring the old app: %v", rollbackErr)
		}
		return fmt.Errorf("installing the update: %w", err)
	}
	if err := os.RemoveAll(backup); err != nil {
		log.Printf("removing the old app bundle: %v", err)
	}
	cmd := relaunchCommand(os.Getpid(), "/usr/bin/open", bundle)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("opening the updated app: %w", err)
	}
	if err := cmd.Process.Release(); err != nil {
		log.Printf("releasing the relaunch helper: %v", err)
	}
	return nil
}

// relaunchCommand returns a detached shell command that waits for pid to exit
// before opening bundle. Opening without -n after exit lets macOS reuse an
// existing pinned Dock icon instead of creating a temporary second icon.
func relaunchCommand(pid int, opener, bundle string) *exec.Cmd {
	const script = `pid=$1
opener=$2
bundle=$3
i=0
while kill -0 "$pid" 2>/dev/null; do
	i=$((i + 1))
	if [ "$i" -ge 300 ]; then
		exit 0
	fi
	sleep 0.1
done
sleep 0.2
exec "$opener" "$bundle"`
	cmd := exec.Command("/bin/sh", "-c", script, "_", strconv.Itoa(pid), opener, bundle)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd
}
