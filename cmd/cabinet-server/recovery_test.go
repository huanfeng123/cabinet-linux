package main

import (
	"cabinet/internal/config"
	"cabinet/internal/resourcebudget"
	"os"
	"path/filepath"
	"testing"
)

func TestUnsafeSavedSettingsRecoverBeforeEngineStarts(t *testing.T) {
	old := budget
	budget = resourcebudget.Limits{MemoryMB: 512, MaxHashMB: 256, MaxThreads: 1}
	defer func() { budget = old }()
	root := t.TempDir()
	path := filepath.Join(root, "configs/cabinet.toml")
	cfg := config.Default()
	cfg.Token = "unchanged"
	cfg.Engine.HashMB = 10240
	cfg.Engine.Threads = 64
	if err := cfg.Save(path); err != nil {
		t.Fatal(err)
	}
	got, err := loadConfig(settings{root: root, configPath: "configs/cabinet.toml"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Engine.HashMB != 128 || got.Engine.Threads != 1 || got.Token != "unchanged" {
		t.Fatal(got.Engine)
	}
	saved, _, err := config.Load(path)
	if err != nil || saved.Engine.HashMB != 128 {
		t.Fatal(err)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0600 {
		t.Fatal("credentials permissions changed")
	}
}
