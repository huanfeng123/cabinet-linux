// cabinet-smoke 模拟原安卓协议，验证已部署服务的鉴权、二维码和真实引擎分析。
package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cabinet/internal/config"
	"cabinet/internal/server"
	"github.com/gorilla/websocket"
)

type options struct {
	root, url, admin string
	checkLimits      bool
}

func main() {
	o := options{}
	flag.StringVar(&o.root, "data-dir", "/var/lib/cabinet-linux", "服务数据目录")
	flag.StringVar(&o.url, "url", "wss://127.0.0.1:9527/ws", "WSS 地址")
	flag.StringVar(&o.admin, "admin", "https://127.0.0.1:9528", "后台地址")
	flag.BoolVar(&o.checkLimits, "check-limits", false, "验证新版服务器拒绝危险算力设置")
	flag.Parse()
	if err := run(o); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(o options) error {
	cfg, created, err := config.Load(filepath.Join(o.root, "configs/cabinet.toml"))
	if err != nil {
		return err
	}
	if created {
		return errors.New("请先启动服务")
	}
	cert, err := server.EnsureCert(filepath.Join(o.root, "cert"))
	if err != nil {
		return err
	}
	want := sha256.Sum256(cert.Certificate[0])
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: true, VerifyConnection: func(cs tls.ConnectionState) error {
		if len(cs.PeerCertificates) == 0 {
			return errors.New("服务未提供证书")
		}
		if sha256.Sum256(cs.PeerCertificates[0].Raw) != want {
			return errors.New("证书指纹不一致")
		}
		return nil
	}}
	if err = checkAdmin(o, tlsConfig); err != nil {
		return err
	}
	return analyze(o, cfg.Token, tlsConfig)
}

func analyze(o options, token string, tlsConfig *tls.Config) error {
	d := websocket.Dialer{TLSClientConfig: tlsConfig, HandshakeTimeout: 10 * time.Second}
	ws, _, err := d.Dial(o.url, nil)
	if err != nil {
		return err
	}
	defer ws.Close()
	_ = ws.SetReadDeadline(time.Now().Add(30 * time.Second))
	if _, err = receive(ws, "hello"); err != nil {
		return err
	}
	if err = ws.WriteJSON(map[string]any{"v": 1, "t": "hello", "client": "cabinet-phone", "ver": "smoke", "caps": []string{"v1"}}); err != nil {
		return err
	}
	if err = ws.WriteJSON(map[string]any{"v": 1, "t": "auth", "token": token}); err != nil {
		return err
	}
	if _, err = receive(ws, "welcome"); err != nil {
		return err
	}
	if o.checkLimits {
		if err := checkGuard(ws); err != nil {
			return err
		}
	}
	fen := "rnbakabnr/9/1c5c1/p1p1p1p1p/9/9/P1P1P1P1P/1C5C1/9/RNBAKABNR w - - 0 1"
	if err = ws.WriteJSON(map[string]any{"v": 1, "t": "position", "fen": fen, "red_go": true, "force": true}); err != nil {
		return err
	}
	result, err := receive(ws, "suggestion")
	if err != nil {
		return err
	}
	sug, ok := result.(*server.Suggestion)
	if !ok || sug.BestMove == "" {
		return errors.New("未收到有效建议")
	}
	fmt.Printf("PASS: 后台鉴权、二维码 PNG、TLS 指纹、安卓握手、真实分析；bestmove=%s source=%s\n", sug.BestMove, sug.Source)
	return nil
}

func receive(ws *websocket.Conn, want string) (any, error) {
	for {
		_, b, err := ws.ReadMessage()
		if err != nil {
			return nil, err
		}
		msg, err := server.ParseFrame(b)
		if err != nil {
			return nil, err
		}
		switch m := msg.(type) {
		case *server.Ping:
			if err = ws.WriteJSON(map[string]any{"v": 1, "t": "pong", "ts": m.Ts}); err != nil {
				return nil, err
			}
		case *server.ErrorFrame:
			return nil, fmt.Errorf("服务错误: %+v", m)
		}
		if bytes.Contains(b, []byte(`"t":"`+want+`"`)) {
			return msg, nil
		}
	}
}

func checkAdmin(o options, tlsConfig *tls.Config) error {
	pass, err := os.ReadFile(filepath.Join(o.root, "admin-password"))
	if err != nil {
		return err
	}
	c := &http.Client{Transport: &http.Transport{TLSClientConfig: tlsConfig}, Timeout: 10 * time.Second}
	defer c.CloseIdleConnections()
	for _, path := range []string{"/", "/qr.png", "/api/status"} {
		r, err := c.Get(o.admin + path)
		if err != nil {
			return err
		}
		r.Body.Close()
		if r.StatusCode != 401 {
			return fmt.Errorf("%s 匿名访问未被拒绝", path)
		}
		req, _ := http.NewRequest("GET", o.admin+path, nil)
		req.SetBasicAuth("admin", strings.TrimSpace(string(pass)))
		r, err = c.Do(req)
		if err != nil {
			return err
		}
		b, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		r.Body.Close()
		if err != nil {
			return err
		}
		if r.StatusCode != 200 {
			return fmt.Errorf("%s 登录后返回 %d", path, r.StatusCode)
		}
		if path == "/qr.png" && !bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")) {
			return errors.New("无效二维码 PNG")
		}
	}
	return nil
}
