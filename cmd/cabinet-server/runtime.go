package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"cabinet/internal/config"
	"cabinet/internal/engine"
	"cabinet/internal/library"
	"cabinet/internal/maintenance"
	"cabinet/internal/server"
	"cabinet/internal/store"
)

type application struct {
	cfg                  *config.Config
	srv                  *server.Server
	eng                  *engine.Engine
	db                   *store.Store
	lib                  *library.Manager
	workers              sync.WaitGroup
	configMu             sync.Mutex
	dataRoot, configFile string
	bookDir              string
	bookMu               sync.Mutex
	engCancel            context.CancelFunc
	maintenance          *maintenance.Manager
}

func assemble(ctx context.Context, cfg *config.Config) (*application, error) {
	a := &application{cfg: cfg, bookDir: cfg.Library.BooksDir}
	var bridge server.EngineBridge
	if cfg.Engine.Enable {
		if _, err := os.Stat(cfg.Engine.Path); err != nil {
			if !os.IsNotExist(err) {
				return nil, fmt.Errorf("引擎不可用: %w", err)
			}
			slog.Warn("尚未安装引擎，请进入网页后台检查官方更新并安装")
		} else {
			a.eng = engine.New(engine.Options{IdleTimeout: engineIdleTimeout, Path: cfg.Engine.Path, NNUE: cfg.Engine.NNUE, Threads: cfg.Engine.Threads, HashMB: cfg.Engine.HashMB, MultiPV: cfg.Engine.MultiPV, Depth: cfg.Engine.Depth, MoveTimeMS: cfg.Engine.MoveTimeMS}, slog.Default())
			a.eng.SetSmart(cfg.Engine.Smart)
			bridge = a.eng
		}
	}
	cert, err := server.EnsureCert(cfg.TLS.CertDir)
	if err != nil {
		return nil, err
	}
	a.srv = server.New(cfg, cert, slog.Default(), bridge)
	a.srv.SetTunePolicy(budget.Normalize)
	a.srv.SetResourceHints(budget.MaxHashMB, budget.MaxThreads)
	if err = a.attachStore(); err != nil {
		return nil, err
	}
	a.lib, err = library.New(cfg.Library.BooksDir, cfg.Library.Order, cfg.Library.Disabled, slog.Default(), a.srv.SetBook)
	if err != nil {
		if a.db != nil {
			_ = a.db.Close()
		}
		return nil, err
	}
	a.srv.SetBook(a.lib.Store())
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		if err := a.lib.Run(ctx); err != nil && ctx.Err() == nil {
			slog.Error("开局库监听失败", "error", err)
		}
	}()
	if a.eng != nil {
		engCtx, stop := context.WithCancel(ctx)
		a.engCancel = stop
		go a.eng.Run(engCtx)
	}
	return a, nil
}

func (a *application) attachStore() error {
	if !a.cfg.Store.Enable {
		return nil
	}
	db, err := store.Open(a.cfg.Store.Path, slog.Default())
	if err != nil {
		return err
	}
	a.db = db
	a.srv.SetSuggestionSink(func(r server.SuggestionRecord) {
		db.Save(store.SuggestionRec{Source: r.Source, FEN: r.FEN, BestMove: r.BestMove, ScoreCP: r.ScoreCP, ScoreMate: r.ScoreMate, PV: r.PV, Depth: r.Depth, GameID: r.GameID})
	})
	a.srv.SetSedimentLookup(func(fen string) (server.SuggestionRecord, bool) {
		r, err := db.LookupByFEN(fen)
		if err != nil || r == nil {
			return server.SuggestionRecord{}, false
		}
		return server.SuggestionRecord{Source: r.Source, FEN: r.FEN, BestMove: r.BestMove, ScoreCP: r.ScoreCP, ScoreMate: r.ScoreMate, PV: r.PV, Depth: r.Depth}, true
	})
	return nil
}

func (a *application) close(cancel context.CancelFunc) {
	cancel()
	if a.maintenance != nil {
		a.maintenance.Close()
	}
	if a.eng != nil {
		select {
		case <-a.eng.Done():
		case <-time.After(8 * time.Second):
			slog.Warn("等待引擎退出超时")
		}
	}
	a.workers.Wait()
	if a.lib != nil {
		a.lib.Close()
	}
	if a.db != nil {
		_ = a.db.Close()
	}
}
