// Package maintenance 提供串行的官方引擎更新与配套回退。
package maintenance

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Options struct {
	Root       string
	Pair       Pair
	StopEngine func()
	Restart    func()
}
type State struct {
	CurrentVersion, AvailableVersion, Message string
	Busy, CanRollback                         bool
	CheckedAt                                 time.Time
}
type Manager struct {
	mu      sync.Mutex
	options Options
	state   State
	release Release
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

func New(o Options) (*Manager, error) {
	if err := o.Pair.Recover(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{options: o, ctx: ctx, cancel: cancel}
	if b, err := os.ReadFile(filepath.Join(o.Root, "engine-update.json")); err == nil {
		_ = json.Unmarshal(b, &m.state)
	}
	if m.state.Busy {
		m.state.Message = "上次维护被中断，已保留可用配套，请重新检查版本"
	}
	if strings.Contains(m.state.Message, "即将自动重启") {
		m.state.Message = "维护已完成，服务已重新启动"
	}
	m.state.Busy = false
	m.state.AvailableVersion = ""
	m.state.CurrentVersion = Version(o.Pair.Engine)
	m.state.CanRollback = o.Pair.CanRollback()
	return m, nil
}

func Version(path string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path)
	cmd.Stdin = strings.NewReader("uci\nquit\n")
	b, err := cmd.Output()
	if err != nil {
		return "未知版本"
	}
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "id name ") {
			return strings.TrimSpace(strings.TrimPrefix(l, "id name "))
		}
	}
	return "Pikafish"
}

func (m *Manager) Snapshot() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.state
	s.CanRollback = m.options.Pair.CanRollback()
	return s
}
func (m *Manager) Close() { m.cancel(); m.wg.Wait() }

func (m *Manager) Action(action string) error {
	if action != "check" && action != "install" && action != "rollback" {
		return fmt.Errorf("未知维护操作")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state.Busy {
		return fmt.Errorf("已有维护任务运行，请稍候")
	}
	if action == "install" && m.release.URL == "" {
		return fmt.Errorf("请先检查官方版本")
	}
	if action == "rollback" && !m.options.Pair.CanRollback() {
		return fmt.Errorf("没有可回退的版本")
	}
	m.state.Busy = true
	m.state.Message = "任务已开始"
	m.wg.Add(1)
	go func() { defer m.wg.Done(); m.job(action) }()
	return nil
}

func (m *Manager) progress(message string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state.Message = message
}
func (m *Manager) finish(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state.Busy = false
	if err != nil {
		m.state.Message = "操作失败：" + err.Error()
		slog.Warn("引擎维护失败", "err", err)
	}
	b, _ := json.Marshal(m.state)
	p := filepath.Join(m.options.Root, "engine-update.json")
	if os.WriteFile(p+".tmp", b, 0600) == nil {
		_ = os.Rename(p+".tmp", p)
	}
}

func (m *Manager) job(action string) {
	var err error
	switch action {
	case "check":
		err = m.check()
	case "install":
		err = m.install()
	case "rollback":
		err = m.rollback()
	}
	m.finish(err)
}
