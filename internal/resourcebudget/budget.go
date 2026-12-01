// Package resourcebudget 以容器配额与宿主机配置中的较小值保护引擎。
package resourcebudget

import (
	"cabinet/internal/config"
	"fmt"
	"strconv"
	"strings"
)

type Limits struct {
	MemoryMB   int64
	MaxHashMB  int
	MaxThreads int
}

func Detect(read func(string) ([]byte, error), cpus int) Limits {
	memory := memoryValue(read, "MemTotal:", 512)
	limited := false
	for _, p := range []string{"/sys/fs/cgroup/memory.max", "/sys/fs/cgroup/memory/memory.limit_in_bytes"} {
		data, err := read(p)
		if err != nil {
			continue
		}
		n, _ := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
		if n > 0 && n/(1<<20) <= memory {
			memory = n / (1 << 20)
			limited = true
		}
	}
	if !limited {
		memory = memoryValue(read, "MemAvailable:", memory)
	}
	cpus = cpuQuota(read, cpus)
	available := memory / 2
	if memory-192 < available {
		available = memory - 192
	}
	hash := int(available/32) * 32
	if hash < 32 {
		hash = 32
	}
	if hash > 10240 {
		hash = 10240
	}
	threadBudget := int((memory - int64(hash)) / 96)
	if threadBudget < 1 {
		threadBudget = 1
	}
	if cpus > threadBudget {
		cpus = threadBudget
	}
	return Limits{MemoryMB: memory, MaxHashMB: hash, MaxThreads: cpus}
}

func memoryValue(read func(string) ([]byte, error), key string, fallback int64) int64 {
	data, err := read("/proc/meminfo")
	if err != nil {
		return fallback
	}
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || f[0] != key {
			continue
		}
		n, _ := strconv.ParseInt(f[1], 10, 64)
		if n > 0 {
			return n / 1024
		}
	}
	return fallback
}

func cpuQuota(read func(string) ([]byte, error), cpus int) int {
	if cpus < 1 {
		cpus = 1
	}
	data, err := read("/sys/fs/cgroup/cpu.max")
	parts := strings.Fields(string(data))
	if err != nil || len(parts) != 2 {
		q, _ := read("/sys/fs/cgroup/cpu/cpu.cfs_quota_us")
		p, _ := read("/sys/fs/cgroup/cpu/cpu.cfs_period_us")
		parts = []string{strings.TrimSpace(string(q)), strings.TrimSpace(string(p))}
	}
	q, _ := strconv.Atoi(parts[0])
	p, _ := strconv.Atoi(parts[1])
	if q <= 0 || p <= 0 {
		return cpus
	}
	n := q / p
	if n < 1 {
		n = 1
	}
	if n < cpus {
		return n
	}
	return cpus
}

func (b Limits) Normalize(kind string, v int) (int, string) {
	switch kind {
	case "hash":
		if v == 0 {
			v = 128
			if v > b.MaxHashMB {
				v = b.MaxHashMB
			}
		}
		if v > b.MaxHashMB {
			return v, fmt.Sprintf("内存设置未应用：服务器可用预算 %dMB，Hash 上限 %dMB，当前请求 %dMB。请选择更小档位。", b.MemoryMB, b.MaxHashMB, v)
		}
	case "threads":
		if v == 0 {
			v = b.MaxThreads
		}
		if v > b.MaxThreads {
			return v, fmt.Sprintf("线程设置未应用：服务器 CPU 配额最多允许 %d 个线程，当前请求 %d。", b.MaxThreads, v)
		}
	}
	return v, ""
}

func (b Limits) Repair(e *config.EngineConfig) []string {
	var warnings []string
	if e.HashMB <= 0 || e.HashMB > b.MaxHashMB {
		before := e.HashMB
		e.HashMB = 128
		if e.HashMB > b.MaxHashMB {
			e.HashMB = b.MaxHashMB
		}
		warnings = append(warnings, fmt.Sprintf("恢复安全 Hash：%dMB → %dMB", before, e.HashMB))
	}
	if e.Threads <= 0 || e.Threads > b.MaxThreads {
		before := e.Threads
		e.Threads = b.MaxThreads
		warnings = append(warnings, fmt.Sprintf("恢复安全线程：%d → %d", before, e.Threads))
	}
	return warnings
}
