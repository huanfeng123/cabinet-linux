package maintenance

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"cabinet/internal/engine"
	"log/slog"
)

func (m *Manager) check() error {
	r, err := Latest(m.ctx)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.release = r
	m.state.AvailableVersion = r.Version
	m.state.CheckedAt = time.Now()
	m.state.Message = "官方最新配套：" + r.Version + "；安装会校验引擎和 NNUE，并保留上一版本。"
	return nil
}

func (m *Manager) install() error {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return fmt.Errorf("当前自动更新仅支持 Linux x86_64")
	}
	tool, err := exec.LookPath("7z")
	if err != nil {
		tool, err = exec.LookPath("7zz")
	}
	if err != nil {
		return fmt.Errorf("未安装 7z 解压工具，请使用含更新工具的部署包")
	}
	stage, err := os.MkdirTemp(m.options.Root, ".engine-update-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	m.progress("正在从 GitHub 官方下载配套包（最多等待 8 分钟）")
	if err = m.packageFile(m.ctx, stage); err != nil {
		return err
	}
	m.progress("正在校验并解压引擎和 NNUE")
	cmd := exec.CommandContext(m.ctx, tool, "x", "-y", "-o"+stage, filepath.Join(stage, "release.7z"), "Pikafish-Linux-x86-64-universal", "pikafish.nnue")
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("解压失败：%s", string(b))
	}
	if err = os.Rename(filepath.Join(stage, "Pikafish-Linux-x86-64-universal"), filepath.Join(stage, "pikafish")); err != nil {
		return err
	}
	if err = os.Chmod(filepath.Join(stage, "pikafish"), 0755); err != nil {
		return err
	}
	if m.options.StopEngine != nil {
		m.options.StopEngine()
	}
	// 停止旧引擎后才验证新引擎，避免小内存服务器同时加载两套模型。
	defer m.restart()
	m.progress("正在验证新引擎与模型（暂时暂停分析）")
	if err = probe(m.ctx, stage); err != nil {
		return err
	}
	if err = m.options.Pair.Install(stage); err != nil {
		return err
	}
	m.progress("配套更新成功，服务即将自动重启")
	return nil
}

func (m *Manager) rollback() error {
	if m.options.StopEngine != nil {
		m.options.StopEngine()
	}
	defer m.restart()
	if err := m.options.Pair.Rollback(); err != nil {
		return err
	}
	m.progress("已回退上一套引擎和模型，服务即将自动重启")
	return nil
}

func (m *Manager) restart() {
	if m.options.Restart != nil {
		go func() { time.Sleep(time.Second); m.options.Restart() }()
	}
}

func probe(ctx context.Context, stage string) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	e := engine.New(engine.Options{Path: filepath.Join(stage, "pikafish"), NNUE: filepath.Join(stage, "pikafish.nnue"), Threads: 1, HashMB: 32, Depth: 1, MoveTimeMS: 500}, slog.Default())
	go e.Run(ctx)
	defer func() { cancel(); <-e.Done() }()
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("新版本验证超时")
		case ev := <-e.Events():
			if ev.Kind == engine.EventState && ev.State == engine.StateReady {
				e.Request("rnbakabnr/9/1c5c1/p1p1p1p1p/9/9/P1P1P1P1P/1C5C1/9/RNBAKABNR w - - 0 1")
			}
			if ev.Kind == engine.EventBestmove && ev.Result != nil && ev.Result.BestMove != "" {
				return nil
			}
		}
	}
}
