//go:build linux

package meter

import (
	"testing"
	"time"
)

func TestParseProcStat(t *testing.T) {
	sample := `cpu  123456 7890 234567 9876543 45678 1234 5678 901 0 0
cpu0 100 10 200 8000 50 1 2 0 0 0
intr 123456789
`
	busy, idle, iowait, err := parseProcStat(sample)
	if err != nil {
		t.Fatal(err)
	}
	// busy = user+nice+system+irq+softirq+steal = 123456+7890+234567+1234+5678+901
	if busy != 373726 {
		t.Errorf("busy = %d, want 373726", busy)
	}
	if idle != 9876543 || iowait != 45678 {
		t.Errorf("idle/iowait = %d/%d, want 9876543/45678", idle, iowait)
	}
	if _, _, _, err := parseProcStat("no cpu line"); err == nil {
		t.Error("parseProcStat: ожидалась ошибка без строки cpu")
	}
}

func TestCPUSampleFirstCallUsesShortWindow(t *testing.T) {
	oldRead, oldWait := cpuTicksRead, cpuFirstSampleWait
	oldCPU, oldHave := prevCPU, prevHave
	defer func() {
		cpuTicksRead, cpuFirstSampleWait = oldRead, oldWait
		prevCPU, prevHave = oldCPU, oldHave
	}()

	// busy, idle, iowait. The first sample has 22% since boot; only the
	// 250ms delta (100 busy / 200 total) gives the current 50%.
	samples := [][3]uint64{
		{200, 900, 50},
		{300, 1000, 50},
		{350, 1000, 50},
	}
	next := 0
	cpuTicksRead = func() (uint64, uint64, uint64, error) {
		s := samples[next]
		next++
		return s[0], s[1], s[2], nil
	}
	var waited time.Duration
	cpuFirstSampleWait = func(d time.Duration) { waited = d }
	prevCPU, prevHave = [3]uint64{}, false

	cpu, iowait := CPUSample()
	if waited != cpuFirstSampleWindow {
		t.Fatalf("first sample waited %s, want %s", waited, cpuFirstSampleWindow)
	}
	if cpu != 50 || iowait != 0 {
		t.Fatalf("first CPU/iowait = %d/%d, want 50/0 (delta, not since boot)", cpu, iowait)
	}

	cpu, iowait = CPUSample()
	if cpu != 100 || iowait != 0 {
		t.Fatalf("second CPU/iowait = %d/%d, want 100/0", cpu, iowait)
	}
}

func TestCPUPercentZeroDelta(t *testing.T) {
	sample := [3]uint64{100, 200, 30}
	if cpu, iowait := cpuDeltaPercent(sample, sample); cpu != -1 || iowait != -1 {
		t.Fatalf("zero CPU delta = %d/%d, want -1/-1", cpu, iowait)
	}
}

func TestParseSwapMemInfo(t *testing.T) {
	sample := `MemTotal:       16384000 kB
SwapTotal:       2097148 kB
SwapFree:        1048574 kB
`
	total, free := parseSwapMemInfo(sample)
	if total != 2097148 || free != 1048574 {
		t.Fatalf("parseSwapMemInfo = (%d, %d), want (2097148, 1048574)", total, free)
	}
	if got := (total - free) * 100 / total; got != 50 {
		t.Errorf("SwapPercent = %d, want 50", got)
	}
}
