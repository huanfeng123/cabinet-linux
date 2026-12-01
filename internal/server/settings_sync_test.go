package server

import (
	"cabinet/internal/config"
	"cabinet/internal/engine"
	"cabinet/internal/resourcebudget"
	"crypto/tls"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNegotiatedSettingsSyncAndRejectedRollback(t *testing.T) {
	e := engine.New(engine.Options{HashMB: 128, Threads: 1, Depth: 20}, slog.Default())
	cfg := config.Default()
	cfg.Token = testToken
	s := New(cfg, tls.Certificate{}, slog.Default(), e)
	s.SetResourceHints(256, 1)
	b := resourcebudget.Limits{MemoryMB: 512, MaxHashMB: 256, MaxThreads: 1}
	s.SetTunePolicy(b.Normalize)
	hs := httptest.NewTLSServer(s.Handler())
	defer hs.Close()
	ws := dialWS(t, "wss"+strings.TrimPrefix(hs.URL, "https")+"/ws")
	recv(t, ws, "hello")
	_ = ws.WriteJSON(Hello{frameBase: frame(TypeHello), Client: ClientName, Ver: "test", Caps: []string{CapV1, "engine-config-v1"}})
	_ = ws.WriteJSON(Auth{frameBase: frame(TypeAuth), Token: testToken})
	recv(t, ws, "welcome")
	first, ok := recv(t, ws, "engine_config").(*EngineConfigFrame)
	if !ok || first.Engine.HashMB != 128 || first.Limits.MaxHashMB != 256 {
		t.Fatalf("bad initial settings: %+v", first)
	}
	hash := 1024
	_ = ws.WriteJSON(SetEngine{frameBase: frame(TypeSetEngine), HashMB: &hash})
	if msg := recv(t, ws, "error").(*ErrorFrame); msg.Code != CodeRateLimited {
		t.Fatal(msg)
	}
	actual := recv(t, ws, "actual settings").(*EngineConfigFrame)
	if actual.Engine.HashMB != 128 {
		t.Fatal("rejected setting was reflected as applied")
	}
	if err := s.TuneEngine("hash", 256); err != nil {
		t.Fatal(err)
	}
	actual = recv(t, ws, "web setting broadcast").(*EngineConfigFrame)
	if actual.Engine.HashMB != 256 {
		t.Fatal("web settings not synced")
	}
}
