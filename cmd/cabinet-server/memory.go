package main

import (
	"runtime"
	"runtime/debug"
)

// Go 堆与独立皮卡鱼进程分别预算；软限制不等同容器总内存限制。
func configureRuntime() {
	debug.SetMemoryLimit(serviceMemoryLimit(budget.MemoryMB))
	runtime.GOMAXPROCS(budget.MaxThreads)
}

func serviceMemoryLimit(memoryMB int64) int64 {
	limit := memoryMB / 8
	if limit < 32 {
		limit = 32
	}
	if limit > 128 {
		limit = 128
	}
	return limit << 20
}
