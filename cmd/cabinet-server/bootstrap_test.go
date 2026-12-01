package main

import (
	"context"
	"testing"
)

func TestFreshServerStartsBeforeEngineInstallation(t *testing.T) {
	cfg, err := loadConfig(settings{root: t.TempDir(), configPath: "cabinet.toml"})
	if err != nil {
		t.Fatal(err)
	}
	cfg.Store.Enable = false
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a, err := assemble(ctx, cfg)
	if err != nil {
		t.Fatalf("首次部署应可进入后台安装引擎: %v", err)
	}
	defer a.close(cancel)
	if a.eng != nil || !cfg.Engine.Enable {
		t.Fatal("缺少引擎时应等待安装，不能永久禁用引擎")
	}
}
