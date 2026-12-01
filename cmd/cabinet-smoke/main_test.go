package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cabinet/internal/server"
	"github.com/gorilla/websocket"
)

func TestReceivePongAndSuggestion(t *testing.T) {
	pong := make(chan string, 1)
	wsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := websocket.Upgrader{}
		ws, err := u.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		_ = ws.SetReadDeadline(time.Now().Add(3 * time.Second))
		_ = ws.WriteMessage(websocket.TextMessage, []byte(`{"v":1,"t":"ping","ts":123}`))
		_, b, err := ws.ReadMessage()
		if err != nil {
			pong <- ""
			return
		}
		pong <- string(b)
		_ = ws.WriteMessage(websocket.TextMessage, []byte(`{"v":1,"t":"suggestion","source":"engine","fen":"test","bestmove":"h2e2","score":{"cp":10},"depth":1,"pv":[]}`))
	}))
	defer wsServer.Close()
	ws, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(wsServer.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.Close()
	_ = ws.SetReadDeadline(time.Now().Add(3 * time.Second))
	result, err := receive(ws, "suggestion")
	if err != nil {
		t.Fatal(err)
	}
	if result.(*server.Suggestion).BestMove != "h2e2" {
		t.Fatal("missing suggestion")
	}
	if !strings.Contains(<-pong, `"t":"pong"`) {
		t.Fatal("missing pong")
	}
}
