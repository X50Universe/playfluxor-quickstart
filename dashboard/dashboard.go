// Package dashboard provides realtime observability metrics for PlayFluxor.
package dashboard

import (
	"fmt"
	"runtime"
	"sync/atomic"
)

// Metrics holds realtime runtime statistics.
type Metrics struct {
	Goroutines  int
	MemAllocMB  float64
	AllocRateMB float64
	GCCycles    uint32
	QueueLen    int64
}

// QueueCounter is an atomic counter tracking the current worker queue depth.
var QueueCounter int64

// Collect reads current runtime metrics and returns a Metrics snapshot.
func Collect() Metrics {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	return Metrics{
		Goroutines:  runtime.NumGoroutine(),
		MemAllocMB:  float64(ms.Alloc) / 1024 / 1024,
		AllocRateMB: float64(ms.TotalAlloc) / 1024 / 1024,
		GCCycles:    ms.NumGC,
		QueueLen:    atomic.LoadInt64(&QueueCounter),
	}
}

// HTMLPage renders a minimal HTML dashboard showing live metrics.
func HTMLPage(m Metrics) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta http-equiv="refresh" content="2">
<title>PlayFluxor Dashboard</title>
<style>
  body { font-family: monospace; background: #0d1117; color: #c9d1d9; margin: 40px; }
  h1   { color: #58a6ff; }
  table{ border-collapse: collapse; width: 400px; }
  td, th { padding: 8px 16px; border: 1px solid #30363d; }
  th   { background: #161b22; color: #8b949e; }
  td.val { color: #3fb950; text-align: right; }
  .footer { margin-top: 24px; color: #484f58; font-size: 12px; }
</style>
</head>
<body>
<h1>⚡ PlayFluxor — Realtime Dashboard</h1>
<p style="color:#8b949e">Auto-refreshes every 2 seconds</p>
<table>
  <tr><th>Metric</th><th>Value</th></tr>
  <tr><td>Goroutines</td>         <td class="val">%d</td></tr>
  <tr><td>Heap Alloc (MB)</td>    <td class="val">%.2f</td></tr>
  <tr><td>Total Alloc (MB)</td>   <td class="val">%.2f</td></tr>
  <tr><td>GC Cycles</td>          <td class="val">%d</td></tr>
  <tr><td>Worker Queue Len</td>   <td class="val">%d</td></tr>
</table>
<p class="footer">PlayFluxor QuickStart · MIT License</p>
</body>
</html>`,
		m.Goroutines,
		m.MemAllocMB,
		m.AllocRateMB,
		m.GCCycles,
		m.QueueLen,
	)
}
