package server

import (
	"cabinet/internal/engine"
	"testing"
	"time"
)

type queuedBridge struct{ *fakeBridge }

func (queuedBridge) CanQueuePositions() bool { return true }

func TestSleepingEngineReceivesPosition(t *testing.T) {
	for _, state := range []string{engine.StateSleeping, engine.StateLoading} {
		for _, force := range []bool{false, true} {
			t.Run(state+map[bool]string{false: "/normal", true: "/force"}[force], func(t *testing.T) {
				fb := newFakeBridge(state)
				fb.onRequest = replayNormalSearch
				url, _ := startTestServerWithBridge(t, queuedBridge{fb})
				ws := dialWS(t, url)
				defer ws.Close()
				handshakeClient(t, ws)
				_ = ws.SetReadDeadline(time.Now().Add(2 * time.Second))
				fen := "rnbakabnr/9/1c5c1/p1p1p1p1p/9/9/P1P1P1P1P/1C5C1/9/RNBAKABNR w - - 0 1"
				_ = ws.WriteJSON(Position{frameBase: frame(TypePosition), Fen: fen, RedGo: true, Force: force})
				for {
					message := recv(t, ws, "休眠/冷启动分析结果")
					if e, ok := message.(*ErrorFrame); ok {
						t.Fatalf("局面不得被拒绝: %+v", e)
					}
					if _, ok := message.(*Suggestion); ok {
						return
					}
				}
			})
		}
	}
}
