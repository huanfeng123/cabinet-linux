package main

import (
	"cabinet/internal/server"
	"fmt"
	"github.com/gorilla/websocket"
	"strings"
)

func checkGuard(ws *websocket.Conn) error {
	for _, hash := range []int{512, 1024, 10240} {
		if err := ws.WriteJSON(map[string]any{"v": 1, "t": "set_engine", "hash_mb": hash}); err != nil {
			return err
		}
		for {
			_, b, err := ws.ReadMessage()
			if err != nil {
				return err
			}
			msg, err := server.ParseFrame(b)
			if err != nil {
				return err
			}
			if p, ok := msg.(*server.Ping); ok {
				_ = ws.WriteJSON(map[string]any{"v": 1, "t": "pong", "ts": p.Ts})
				continue
			}
			if e, ok := msg.(*server.ErrorFrame); ok {
				if e.Code != server.CodeRateLimited || !strings.Contains(e.Message, "上限") {
					return fmt.Errorf("调参保护未返回预期提示: %s", e.Message)
				}
				break
			}
		}
	}
	fmt.Println("PASS: 手机端 512/1024/10240MB 超限设置全部拒绝，连接保持可用")
	return nil
}
