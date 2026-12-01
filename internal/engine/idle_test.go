package engine

import (
	"context"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"
)

func TestIdleEngineReleasesProcessAndResumesLatestSettings(t *testing.T) {
	original := procStarter
	defer func() { procStarter = original }()
	var starts atomic.Int32
	started := make(chan *fakeEngine, 2)
	procStarter = func(Options) (proc, error) {
		starts.Add(1)
		fake := &fakeEngine{out: make(chan string, 256), quit: make(chan struct{})}
		started <- fake
		p := &fakeProc{stdin: make(chan string, 64), lines: fake.out, quit: fake.quit}
		go fake.loop(p.stdin)
		return p, nil
	}
	opts := testOpts()
	opts.IdleTimeout = 40 * time.Millisecond
	e := New(opts, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	defer func() { cancel(); <-e.Done() }()
	go e.Run(ctx)
	waitState(t, e, e.Events(), StateSleeping)
	if starts.Load() != 0 {
		t.Fatal("空闲启动不得加载引擎")
	}
	fen := "rnbakabnr/9/1c5c1/p1p1p1p1p/9/9/P1P1P1P1P/1C5C1/9/RNBAKABNR w - - 0 1"
	for want := int32(1); want <= 2; want++ {
		e.Request(fen)
		waitIdleBest(t, e)
		waitState(t, e, e.Events(), StateSleeping)
		if starts.Load() != want {
			t.Fatalf("进程启动次数: %d", starts.Load())
		}
		fake := <-started
		if want == 2 && !hasCmd(fake.cmds(), "setoption name Hash value 32") {
			t.Fatal("唤醒进程未应用休眠期间的新 Hash 参数")
		}
		e.SetHashMB(32)
		if e.HashMB() != 32 {
			t.Fatal("休眠期间丢失参数")
		}
	}
}

func waitIdleBest(t *testing.T, e *Engine) {
	t.Helper()
	timeout := time.After(3 * time.Second)
	for {
		select {
		case event := <-e.Events():
			if event.Kind == EventBestmove {
				return
			}
		case <-timeout:
			t.Fatal("休眠唤醒后分析超时")
		}
	}
}
