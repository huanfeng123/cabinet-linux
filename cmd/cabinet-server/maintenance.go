package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cabinet/internal/library"
	"cabinet/internal/maintenance"
	"cabinet/internal/webadmin"
)

func (a *application) attachMaintenance(root string, restart context.CancelFunc) error {
	manager, err := maintenance.New(maintenance.Options{Root: root, Pair: maintenance.Pair{Engine: a.cfg.Engine.Path, Net: a.cfg.Engine.NNUE}, StopEngine: a.pauseEngine, Restart: restart})
	if err != nil {
		return err
	}
	a.maintenance = manager
	return nil
}
func (a *application) pauseEngine() {
	if a.engCancel == nil {
		return
	}
	a.engCancel()
	select {
	case <-a.eng.Done():
	case <-time.After(8 * time.Second):
		slog.Warn("等待旧引擎停止超时")
	}
}

func (a *application) importBook(name string, r io.Reader) error {
	if !a.bookMu.TryLock() {
		return fmt.Errorf("已有开局库导入任务，请稍候")
	}
	defer a.bookMu.Unlock()
	if !webadmin.ValidBookName(name) {
		return fmt.Errorf("无效 OBK 文件名")
	}
	dir := a.bookDir
	stage, err := os.MkdirTemp(filepath.Dir(dir), ".book-import-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	src := filepath.Join(stage, name)
	f, err := os.Create(src)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, io.LimitReader(r, (64<<20)+1))
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if n > 64<<20 {
		return fmt.Errorf("文件超过 64MB")
	}
	obk, _, cleanup, err := library.PrepareImport(src, slog.Default())
	defer cleanup()
	if err != nil {
		return err
	}
	target := filepath.Join(dir, name)
	if _, err = os.Stat(target); err == nil {
		if err = copyBook(target, target+".previous"); err != nil {
			return err
		}
	}
	if err = copyBook(obk, target); err != nil {
		return err
	}
	journal.Add("INFO", "开局库已导入："+name)
	return nil
}

func copyBook(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.CreateTemp(filepath.Dir(dst), ".book-copy-")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	_, err = io.Copy(out, in)
	if err == nil {
		err = out.Sync()
	}
	closeErr := out.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(out.Name(), dst)
}

func (a *application) toggleBook(name string, enabled bool) error {
	if !webadmin.ValidBookName(name + ".obk") {
		return fmt.Errorf("无效库名")
	}
	a.configMu.Lock()
	defer a.configMu.Unlock()
	exists := false
	for _, b := range a.lib.Books() {
		if b.Name == name {
			exists = true
		}
	}
	if !exists {
		return fmt.Errorf("开局库不存在")
	}
	snapshot := *a.cfg
	disabled := []string{}
	for _, n := range snapshot.Library.Disabled {
		if n != name {
			disabled = append(disabled, n)
		}
	}
	if !enabled {
		disabled = append(disabled, name)
	}
	snapshot.Library.Disabled = disabled
	root := a.dataRoot
	path := a.configFile
	saved := snapshot
	saved.UnresolvePaths(root)
	if err := saved.Save(path); err != nil {
		return err
	}
	if err := a.lib.SetOrdering(snapshot.Library.Order, disabled); err != nil {
		return err
	}
	a.cfg = &snapshot
	journal.Add("INFO", "开局库状态已更新："+strings.TrimSpace(name))
	return nil
}
