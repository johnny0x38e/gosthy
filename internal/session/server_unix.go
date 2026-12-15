//go:build darwin || linux

package session

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"os/user"
	"runtime"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

// cpuModelFromProc reads the CPU name Linux writes to /proc/cpuinfo. x86
// calls it "model name"; ARM boards use "Model", "Hardware", or "Processor".
func cpuModelFromProc(data string) string {
	for _, key := range []string{"model name", "Model", "Hardware", "Processor"} {
		if value := procField(data, key); value != "" {
			return value
		}
	}
	return ""
}

// memTotalFromProc reads the memory the kernel sees, in bytes.
func memTotalFromProc(data string) uint64 {
	fields := strings.Fields(procField(data, "MemTotal"))
	if len(fields) == 0 {
		return 0
	}
	kb, err := strconv.ParseUint(fields[0], 10, 64)
	if err != nil {
		return 0
	}
	return kb << 10
}

func procField(data, name string) string {
	for line := range strings.SplitSeq(data, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(key) == name {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// lockFile locks f for this process, or fails at once when another holds
// it.
func lockFile(f *os.File) error { return unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB) }

func lockBusy(err error) bool { return errors.Is(err, unix.EWOULDBLOCK) }

func executableBusy(error) bool { return false }

// detached starts the server in a session of its own, which outlives the
// app's.
func detached() *syscall.SysProcAttr { return &syscall.SysProcAttr{Setsid: true} }

// hostInfo describes this machine; it may take a second.
func hostInfo() HostInfo {
	h := HostInfo{}
	if u, err := user.Current(); err == nil {
		h.User = u.Username
		h.Home = u.HomeDir
	}
	out := func(name string, args ...string) string {
		b, err := exec.Command(name, args...).Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(b))
	}
	if runtime.GOOS == "darwin" {
		h.Name = out("scutil", "--get", "ComputerName")
		h.OS = "macOS " + out("sw_vers", "-productVersion")
		h.Chip = sysctlString("machdep.cpu.brand_string")
		h.Memory = sysctlUint64("hw.memsize")
		var hw struct {
			Data []struct {
				MachineName string `json:"machine_name"`
				ChipType    string `json:"chip_type"`
			} `json:"SPHardwareDataType"`
		}
		if json.Unmarshal(
			[]byte(out("system_profiler", "SPHardwareDataType", "-json", "-detailLevel", "mini")),
			&hw,
		) == nil &&
			len(hw.Data) > 0 {
			h.Model = hw.Data[0].MachineName
			if hw.Data[0].ChipType != "" {
				h.Chip = hw.Data[0].ChipType
			}
		}
		if h.Model == "" {
			h.Model = sysctlString("hw.model")
		}
	} else {
		h.Name, _ = os.Hostname()
		h.OS = runtime.GOOS
		if b, err := os.ReadFile("/etc/os-release"); err == nil {
			for l := range strings.SplitSeq(string(b), "\n") {
				if v, ok := strings.CutPrefix(l, "PRETTY_NAME="); ok {
					h.OS, _ = strconv.Unquote(v)
				}
			}
		}
		h.Model = "Linux"
		if b, err := os.ReadFile("/proc/cpuinfo"); err == nil {
			h.Chip = cpuModelFromProc(string(b))
		}
		if b, err := os.ReadFile("/proc/meminfo"); err == nil {
			h.Memory = memTotalFromProc(string(b))
		}
	}
	if h.Name == "" {
		h.Name, _ = os.Hostname()
		h.Name = strings.TrimSuffix(h.Name, ".local")
	}
	return h
}
