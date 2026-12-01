package main

import (
	"os"
	"path/filepath"
	"testing"

	"cabinet/internal/config"
	"cabinet/internal/server"
	"crypto/tls"
	"log/slog"
)

func TestFirstRunAndRestart(t *testing.T) {
	root := t.TempDir()
	o := settings{root: root, configPath: "configs/cabinet.toml"}
	first, err := loadConfig(o)
	if err != nil {
		t.Fatal(err)
	}
	if first.Engine.Path != filepath.Join(root, "library/engine/pikafish") {
		t.Fatal(first.Engine.Path)
	}
	second, err := loadConfig(o)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Token) != 64 || first.Token != second.Token {
		t.Fatal("pairing token changed on restart")
	}
	p := filepath.Join(root, "admin-password")
	a, err := adminPassword(p)
	if err != nil {
		t.Fatal(err)
	}
	b, err := adminPassword(p)
	if err != nil || a != b {
		t.Fatal("admin password changed")
	}
	info, _ := os.Stat(p)
	if info.Mode().Perm() != 0600 {
		t.Fatal("password file permissions")
	}
}

func TestPersistMultipleSettings(t *testing.T) {
	root := t.TempDir()
	cfg, err := loadConfig(settings{root: root, configPath: "cabinet.toml"})
	if err != nil {
		t.Fatal(err)
	}
	// 原服务 TuneEngine 需要真实调参接口；在这里直接调用注册回调通过同包以外不可见，
	// 使用可调引擎并走公共 API 验证端到端保存链。
	eng := newTestEngine()
	a := &application{cfg: cfg, srv: server.New(cfg, tls.Certificate{}, slog.Default(), eng)}
	path := filepath.Join(root, "cabinet.toml")
	a.persist(path, root)
	for kind, v := range map[string]int{"depth": 18, "hash": 512} {
		if err := a.srv.TuneEngine(kind, v); err != nil {
			t.Fatal(err)
		}
	}
	got, _, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Engine.Depth != 18 || got.Engine.HashMB != 512 {
		t.Fatal(got.Engine)
	}
	if filepath.IsAbs(got.Engine.Path) {
		t.Fatal("absolute path persisted")
	}
}
