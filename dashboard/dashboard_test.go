package dashboard_test

import (
	"strings"
	"testing"

	"github.com/caokhang91/playfluxor-quickstart/dashboard"
)

func TestCollectReturnsPositiveGoroutines(t *testing.T) {
	m := dashboard.Collect()
	if m.Goroutines <= 0 {
		t.Errorf("expected positive goroutine count, got %d", m.Goroutines)
	}
}

func TestCollectReturnsNonNegativeMemory(t *testing.T) {
	m := dashboard.Collect()
	if m.MemAllocMB < 0 {
		t.Errorf("expected non-negative MemAllocMB, got %f", m.MemAllocMB)
	}
}

func TestHTMLPageContainsMetrics(t *testing.T) {
	m := dashboard.Metrics{
		Goroutines:  42,
		MemAllocMB:  1.23,
		AllocRateMB: 5.67,
		GCCycles:    7,
		QueueLen:    100,
	}
	page := dashboard.HTMLPage(m)
	for _, want := range []string{"42", "1.23", "5.67", "7", "100", "PlayFluxor"} {
		if !strings.Contains(page, want) {
			t.Errorf("HTMLPage missing expected value %q", want)
		}
	}
}
