// Package webadmin 提供独立于桌面界面的扫码配对后台。
package webadmin

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/skip2/go-qrcode"
)

type Options struct {
	PublicURL   string
	Token       string
	Fingerprint string
	Password    string
	Snapshot    func() any
	Tune        func(string, int) error
	Maintain    func(string) error
	ImportBook  func(string, io.Reader) error
	ToggleBook  func(string, bool) error
}

// PairingURL 保持原安卓客户端 u/k/f 三字段契约。
func PairingURL(o Options) string {
	q := url.Values{"u": {o.PublicURL}, "k": {o.Token}, "f": {o.Fingerprint}}
	return "cabinet://connect?" + q.Encode()
}

func validate(o Options) error {
	u, err := url.Parse(o.PublicURL)
	if err != nil || u.Scheme != "wss" || u.Hostname() == "" || u.Path != "/ws" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("public-url 必须为 wss://主机:端口/ws")
	}
	fp, err := hex.DecodeString(o.Fingerprint)
	if err != nil || len(fp) != sha256.Size {
		return errors.New("无效的证书指纹")
	}
	if o.Password == "" || o.Token == "" {
		return errors.New("管理密码与配对令牌不能为空")
	}
	return nil
}

// New 所有页面均要求独立管理密码，避免匿名获取手机配对令牌。
func New(o Options) (http.Handler, error) {
	if err := validate(o); err != nil {
		return nil, err
	}
	png, err := qrcode.Encode(PairingURL(o), qrcode.Medium, 384)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	maintenanceRoutes(mux, o)
	mux.HandleFunc("/api/tune", tuneHandler(o))
	mux.HandleFunc("/app.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write([]byte(appJS))
	})
	mux.HandleFunc("/style.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write([]byte(styleCSS))
	})
	mux.HandleFunc("/qr.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(png)
	})
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var status any = map[string]string{"state": "running"}
		if o.Snapshot != nil {
			status = o.Snapshot()
		}
		_ = json.NewEncoder(w).Encode(status)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = page.Execute(w, map[string]string{"URL": o.PublicURL, "Fingerprint": o.Fingerprint, "Link": PairingURL(o)})
	})
	return protect(o.Password, mux), nil
}

func protect(password string, next http.Handler) http.Handler {
	want := sha256.Sum256([]byte(password))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'self'; frame-ancestors 'none'; base-uri 'none'")
		user, p, ok := r.BasicAuth()
		got := sha256.Sum256([]byte(p))
		if !ok || user != "admin" || subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="Cabinet", charset="UTF-8"`)
			http.Error(w, "需要管理账号", http.StatusUnauthorized)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" && !(r.Method == "POST" && strings.HasPrefix(r.URL.Path, "/api/")) {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "不支持的方法", 405)
			return
		}
		// 配对参数仅来自启动配置，绝不使用浏览器的 Host 构造二维码。
		if strings.Contains(r.URL.Path, "..") {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
