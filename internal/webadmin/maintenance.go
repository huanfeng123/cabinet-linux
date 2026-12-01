package webadmin

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
)

func maintenanceRoutes(mux *http.ServeMux, o Options) {
	for _, action := range []string{"check", "install", "rollback"} {
		mux.HandleFunc("/api/engine/"+action, func(w http.ResponseWriter, r *http.Request) {
			var input struct{}
			if !decodeAction(w, r, &input) {
				return
			}
			if o.Maintain == nil {
				http.Error(w, "维护功能尚未启用", 503)
				return
			}
			if err := o.Maintain(action); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			writeOK(w)
		})
	}
	mux.HandleFunc("/api/books/toggle", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Name    string `json:"name"`
			Enabled bool   `json:"enabled"`
		}
		if !decodeAction(w, r, &input) {
			return
		}
		if o.ToggleBook == nil {
			http.Error(w, "开局库管理尚未启用", 503)
			return
		}
		if err := o.ToggleBook(input.Name, input.Enabled); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeOK(w)
	})
	mux.HandleFunc("/api/books/import", bookUpload(o))
}

func bookUpload(o Options) http.HandlerFunc {
	slot := make(chan struct{}, 1)
	return func(w http.ResponseWriter, r *http.Request) {
		if !sameOrigin(w, r) {
			return
		}
		select {
		case slot <- struct{}{}:
			defer func() { <-slot }()
		default:
			http.Error(w, "已有上传任务，请稍候", 429)
			return
		}
		if o.ImportBook == nil {
			http.Error(w, "开局库管理尚未启用", 503)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, (64<<20)+(1<<20))
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			http.Error(w, "上传失败，单文件最多 64MB", 400)
			return
		}
		if r.MultipartForm != nil {
			defer r.MultipartForm.RemoveAll()
		}
		f, h, err := r.FormFile("book")
		if err != nil {
			http.Error(w, "请选择 OBK 文件", 400)
			return
		}
		defer f.Close()
		if h.Size > 64<<20 || !ValidBookName(h.Filename) {
			http.Error(w, "文件过大或文件名无效，仅支持 OBK", 400)
			return
		}
		if err = o.ImportBook(h.Filename, io.LimitReader(f, (64<<20)+1)); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeOK(w)
	}
}

func ValidBookName(name string) bool {
	return name != "" && len(name) < 180 && filepath.Base(name) == name && !strings.ContainsAny(name, `/\`+"\x00") && !strings.Contains(name, "..") && strings.EqualFold(filepath.Ext(name), ".obk")
}
func writeOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprint(w, `{"ok":true}`)
}
