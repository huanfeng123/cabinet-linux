package webadmin

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

func sameOrigin(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != "POST" || r.Header.Get("Origin") != "https://"+r.Host || r.Header.Get("X-Cabinet-Request") != "1" {
		http.Error(w, "请从后台页面提交操作", http.StatusForbidden)
		return false
	}
	return true
}

func decodeAction(w http.ResponseWriter, r *http.Request, v any) bool {
	if !sameOrigin(w, r) {
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		http.Error(w, "请求格式错误", 400)
		return false
	}
	if err := d.Decode(new(any)); !errors.Is(err, io.EOF) {
		http.Error(w, "只能提交一个操作", 400)
		return false
	}
	return true
}

func tuneHandler(o Options) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Kind  string `json:"kind"`
			Value int    `json:"value"`
		}
		if !decodeAction(w, r, &input) {
			return
		}
		if o.Tune == nil {
			http.Error(w, "当前服务不支持调参", 503)
			return
		}
		if err := o.Tune(input.Kind, input.Value); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}
}
