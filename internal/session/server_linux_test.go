//go:build linux

package session

import "testing"

func TestCPUModelFromProc(t *testing.T) {
	for _, tc := range []struct {
		name string
		data string
		want string
	}{
		{
			"x86",
			"processor\t: 0\nmodel name\t: 13th Gen Intel(R) Core(TM) i5-13400\n",
			"13th Gen Intel(R) Core(TM) i5-13400",
		},
		{
			"arm board",
			"processor\t: 0\nHardware\t: BCM2835\nModel\t: Raspberry Pi 4 Model B Rev 1.4\n",
			"Raspberry Pi 4 Model B Rev 1.4",
		},
		{
			"arm processor",
			"processor\t: 0\nProcessor\t: ARMv7 Processor rev 3 (v7l)\n",
			"ARMv7 Processor rev 3 (v7l)",
		},
		{"missing", "processor\t: 0\n", ""},
	} {
		if got := cpuModelFromProc(tc.data); got != tc.want {
			t.Errorf("%s: CPU model %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestMemTotalFromProc(t *testing.T) {
	data := "MemTotal:       16039488 kB\nMemFree:         1400000 kB\n"
	if got, want := memTotalFromProc(data), uint64(16039488)<<10; got != want {
		t.Errorf("MemTotal %d bytes, want %d", got, want)
	}
	for _, data := range []string{"", "MemTotal: unknown kB\n", "MemFree: 12 kB\n"} {
		if got := memTotalFromProc(data); got != 0 {
			t.Errorf("malformed meminfo %q reads %d bytes", data, got)
		}
	}
}

func TestHostInfoReadsLinuxHardware(t *testing.T) {
	h := hostInfo()
	if h.Chip == "" {
		t.Error("hostInfo did not read the CPU model")
	}
	if h.Memory == 0 {
		t.Error("hostInfo did not read the total memory")
	}
}
