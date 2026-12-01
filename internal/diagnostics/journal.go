// Package diagnostics 提供有界的诊断记录，不保存棋盘和配对凭据。
package diagnostics

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

type Event struct {
	Time    time.Time
	Level   string
	Message string
}
type Journal struct {
	mu     sync.Mutex
	events []Event
}

func (j *Journal) Events() []Event {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]Event{}, j.events...)
}
func (j *Journal) Add(level, message string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.events = append(j.events, Event{Time: time.Now(), Level: level, Message: message})
	if len(j.events) > 50 {
		j.events = append([]Event(nil), j.events[len(j.events)-50:]...)
	}
}

type Handler struct {
	Next    slog.Handler
	Journal *Journal
}

func (h Handler) Enabled(c context.Context, l slog.Level) bool { return h.Next.Enabled(c, l) }
func (h Handler) Handle(c context.Context, r slog.Record) error {
	if r.Level >= slog.LevelWarn {
		message := r.Message
		r.Attrs(func(a slog.Attr) bool {
			if a.Key == "reason" || a.Key == "err" || a.Key == "error" {
				message += "：" + a.Value.String()
			}
			return true
		})
		h.Journal.Add(r.Level.String(), message)
	}
	if r.Level == slog.LevelInfo {
		switch r.Message {
		case "建议下发", "收到局面", "引擎请求已提交":
			return nil
		}
	}
	return h.Next.Handle(c, r)
}
func (h Handler) WithAttrs(a []slog.Attr) slog.Handler {
	return Handler{Next: h.Next.WithAttrs(a), Journal: h.Journal}
}
func (h Handler) WithGroup(g string) slog.Handler {
	return Handler{Next: h.Next.WithGroup(g), Journal: h.Journal}
}
