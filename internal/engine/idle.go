package engine

import (
	"context"
	"errors"
)

var errEngineIdle = errors.New("引擎空闲休眠")

// 按需引擎在加载模型期间也保留最新请求。
func (e *Engine) CanQueuePositions() bool { return e.opts.IdleTimeout > 0 }

// 唤醒信号不携带任务，最新请求仍只存在 pending 槽，避免重复或丢失。
func (e *Engine) signalWork() {
	select {
	case e.workNotify <- struct{}{}:
	default:
	}
}

// 退出子进程后才通知休眠，状态出现时 Hash 和 NNUE 已可由操作系统回收。
func (e *Engine) awaitWork(ctx context.Context) bool {
	e.searching.Store(false)
	e.setState(StateSleeping)
	for {
		if ctx.Err() != nil {
			return false
		}
		if len(e.pending) > 0 {
			return true
		}
		select {
		case <-e.workNotify:
		case <-ctx.Done():
			return false
		}
	}
}
