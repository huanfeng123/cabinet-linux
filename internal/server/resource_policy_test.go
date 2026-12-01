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

func TestUnsafeTuningDoesNotApplyOrPersist(t *testing.T) {
	e := engine.New(engine.Options{HashMB: 128, Threads: 1}, slog.Default())
	s := New(config.Default(), tls.Certificate{}, slog.Default(), e)
	b := resourcebudget.Limits{MemoryMB: 512, MaxHashMB: 256, MaxThreads: 1}
	s.SetTunePolicy(b.Normalize)
	writes := 0
	s.SetTunePersist(func(string, int) { writes++ })
	if s.TuneEngine("hash", 1024) == nil {
		t.Fatal("unsafe hash accepted")
	}
	if e.HashMB() != 128 || writes != 0 {
		t.Fatal("unsafe value applied or persisted")
	}
	if err := s.TuneEngine("hash", 0); err != nil || e.HashMB() != 128 {
		t.Fatal(err, e.HashMB())
	}
	if err := s.TuneEngine("hash", 256); err != nil || e.HashMB() != 256 || writes != 1 {
		t.Fatal(err, writes)
	}
}

func TestMobileBudgetErrorDoesNotTriggerRecognition(t *testing.T) {
	e := engine.New(engine.Options{HashMB: 128, Threads: 1, Depth: 20}, slog.Default())
	cfg := config.Default()
	cfg.Token = testToken
	s := New(cfg, tls.Certificate{}, slog.Default(), e)
	b := resourcebudget.Limits{MemoryMB: 512, MaxHashMB: 256, MaxThreads: 1}
	s.SetTunePolicy(b.Normalize)
	hs := httptest.NewTLSServer(s.Handler())
	defer hs.Close()
	ws := dialWS(t, "wss"+strings.TrimPrefix(hs.URL, "https")+"/ws")
	recv(t, ws, "hello")
	_ = ws.WriteJSON(Hello{frameBase: frame(TypeHello), Client: ClientName, Ver: "test", Caps: []string{CapV1}})
	_ = ws.WriteJSON(Auth{frameBase: frame(TypeAuth), Token: testToken})
	recv(t, ws, "welcome")
	hash, depth := 1024, 12
	_ = ws.WriteJSON(SetEngine{frameBase: frame(TypeSetEngine), HashMB: &hash, Depth: &depth})
	msg, ok := recv(t, ws, "error").(*ErrorFrame)
	if !ok || msg.Code != CodeRateLimited || !strings.Contains(msg.Message, "256MB") {
		t.Fatalf("wrong mobile error: %+v", msg)
	}
	if e.HashMB() != 128 || e.Depth() != 20 {
		t.Fatal("partially applied invalid mobile frame")
	}
}
