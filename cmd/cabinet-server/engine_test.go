package main

import (
	"cabinet/internal/engine"
	"log/slog"
)

// 不启动进程，只验证公开调参接口与配置持久化的连线。
func newTestEngine() *engine.Engine {
	return engine.New(engine.Options{Path: "unused", Depth: 20, HashMB: 256, Threads: 1, MultiPV: 1}, slog.Default())
}
