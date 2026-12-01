package main

import (
	"errors"
	"log/slog"
	"os"
	"strings"

	"cabinet/internal/server"
)

func adminPassword(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err == nil {
		password := strings.TrimSpace(string(b))
		if len(password) < 16 {
			return "", errors.New("管理密码至少需要 16 个字符")
		}
		return password, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	password, err := server.GenerateToken()
	if err != nil {
		return "", err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	_, writeErr := f.WriteString(password + "\n")
	closeErr := f.Close()
	if writeErr != nil {
		return "", writeErr
	}
	return password, closeErr
}

func (a *application) persist(path, root string) {
	a.dataRoot = root
	a.configFile = path
	a.srv.SetTunePersist(func(kind string, v int) {
		a.configMu.Lock()
		defer a.configMu.Unlock()
		snapshot := *a.cfg
		switch kind {
		case "depth":
			snapshot.Engine.Depth = v
		case "movetime":
			snapshot.Engine.MoveTimeMS = v
		case "hash":
			snapshot.Engine.HashMB = v
		case "threads":
			snapshot.Engine.Threads = v
		case "multipv":
			snapshot.Engine.MultiPV = v
		case "smart":
			snapshot.Engine.Smart = v != 0
		default:
			return
		}
		// 只保存副本，避免并发读取配置时产生数据竞争。
		snapshot.UnresolvePaths(root)
		if err := snapshot.Save(path); err != nil {
			slog.Error("保存算力参数失败", "error", err)
			return
		}
		snapshot.ResolvePaths(root)
		// 保存链维护独立快照；服务运行参数以引擎原子字段为准。
		a.cfg = &snapshot
	})
}
