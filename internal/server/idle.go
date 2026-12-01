package server

import "cabinet/internal/engine"

// 冷启动期间继续接收最新局面，避免加载模型时的新走子被旧门槛拒绝。
func (s *Server) acceptsEnginePosition() bool {
	switch s.EngineState() {
	case engine.StateReady, engine.StateSleeping:
		return true
	case engine.StateLoading:
		queue, ok := s.eng.(interface{ CanQueuePositions() bool })
		return ok && queue.CanQueuePositions()
	}
	return false
}
