package main

import (
	"cabinet/internal/diagnostics"
	"cabinet/internal/resourcebudget"
	"cabinet/internal/server"
	"os"
	"runtime"
	"strconv"
	"strings"
)

var journal diagnostics.Journal
var budget = resourcebudget.Detect(os.ReadFile, runtime.NumCPU())

func (a *application) dashboard() any {
	s := a.srv.ConsoleSnapshot()
	memory := int64(0)
	if b, err := os.ReadFile("/sys/fs/cgroup/memory.current"); err == nil {
		n, _ := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
		memory = n / (1 << 20)
	}
	return map[string]any{"Engine": s.Engine, "Clients": s.Clients, "Limits": budget, "Version": server.Version, "MemoryUsedMB": memory, "Events": journal.Events(), "Books": a.lib.Books(), "Maintenance": a.maintenance.Snapshot()}
}
