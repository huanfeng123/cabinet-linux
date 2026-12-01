// cabinet-server 是不依赖桌面、OpenGL 或托盘的服务器入口。
package main

import (
	"cabinet/internal/diagnostics"
	"cabinet/internal/maintenance"
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"cabinet/internal/config"
	"cabinet/internal/server"
	"cabinet/internal/webadmin"
)

var engineIdleTimeout = 2 * time.Minute

type settings struct{ root, configPath, publicURL, adminBind, passwordFile string }

func main() {
	configureRuntime()
	slog.SetDefault(slog.New(diagnostics.Handler{Next: slog.NewTextHandler(os.Stderr, nil), Journal: &journal}))
	o := settings{}
	flag.StringVar(&o.root, "data-dir", ".", "证书、配置和数据根目录")
	flag.StringVar(&o.configPath, "config", "configs/cabinet.toml", "配置路径，相对 data-dir")
	flag.StringVar(&o.publicURL, "public-url", "", "手机可访问的 wss://主机:9527/ws")
	flag.StringVar(&o.adminBind, "admin-bind", ":9528", "HTTPS 管理后台监听地址")
	flag.StringVar(&o.passwordFile, "admin-password-file", "admin-password", "管理密码文件，相对 data-dir")
	flag.DurationVar(&engineIdleTimeout, "engine-idle-timeout", 2*time.Minute, "引擎空闲多久释放内存，0 禁用休眠")
	flag.Parse()
	if err := start(o); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func start(o settings) error {
	if o.publicURL == "" {
		return errors.New("必须指定 -public-url，例如 wss://服务器IP:9527/ws")
	}
	root, err := filepath.Abs(o.root)
	if err != nil {
		return err
	}
	o.root = root
	if err = os.MkdirAll(root, 0700); err != nil {
		return err
	}
	cfg, err := loadConfig(o)
	if err != nil {
		return err
	}
	password, err := adminPassword(resolve(root, o.passwordFile))
	if err != nil {
		return err
	}
	cert, err := server.EnsureCert(cfg.TLS.CertDir)
	if err != nil {
		return err
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	app, err := assemble(ctx, cfg)
	if err != nil {
		return err
	}
	defer app.close(cancel)
	if err = app.attachMaintenance(root, cancel); err != nil {
		return err
	}
	app.persist(resolve(root, o.configPath), root)
	admin, err := adminServer(o, app, adminCredentials{cert: cert, password: password})
	if err != nil {
		return err
	}
	fmt.Printf("HTTPS 后台监听 %s；用户 admin；密码文件 %s\n", o.adminBind, resolve(root, o.passwordFile))
	return serve(ctx, app.srv, admin)
}

type adminCredentials struct {
	cert     tls.Certificate
	password string
}

func adminServer(o settings, app *application, credentials adminCredentials) (*http.Server, error) {
	fp, err := server.CertificateFingerprint(credentials.cert)
	if err != nil {
		return nil, err
	}
	h, err := webadmin.New(webadmin.Options{PublicURL: o.publicURL, Token: app.cfg.Token, Fingerprint: fp, Password: credentials.password, Snapshot: app.dashboard, Tune: app.srv.TuneEngine, Maintain: app.maintenance.Action, ImportBook: app.importBook, ToggleBook: app.toggleBook})
	if err != nil {
		return nil, err
	}
	return &http.Server{Addr: o.adminBind, Handler: h, TLSConfig: &tls.Config{Certificates: []tls.Certificate{credentials.cert}, MinVersion: tls.VersionTLS12}, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 60 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}, nil
}

func serve(ctx context.Context, srv *server.Server, admin *http.Server) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 2)
	go func() { done <- srv.Run(ctx) }()
	go func() { done <- admin.ListenAndServeTLS("", "") }()
	var result error
	remaining := 2
	select {
	case result = <-done:
		remaining--
	case <-ctx.Done():
	}
	cancel()
	stop, cancelStop := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancelStop()
	if err := admin.Shutdown(stop); err != nil {
		_ = admin.Close()
	}
	for remaining > 0 {
		select {
		case err := <-done:
			remaining--
			if result == nil && !errors.Is(err, http.ErrServerClosed) {
				result = err
			}
		case <-stop.Done():
			return errors.New("等待服务退出超时")
		}
	}
	if errors.Is(result, http.ErrServerClosed) {
		return nil
	}
	return result
}

func resolve(root, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(root, path)
}

func loadConfig(o settings) (*config.Config, error) {
	path := resolve(o.root, o.configPath)
	cfg, created, err := config.Load(path)
	if err != nil {
		return nil, err
	}
	if created {
		cfg.Engine.Path = "library/engine/pikafish"
		cfg.Engine.HashMB = 128
		cfg.Engine.Threads = 1
		cfg.Engine.MoveTimeMS = 1000
	}
	if cfg.Token == "" {
		cfg.Token, err = server.GenerateToken()
		if err != nil {
			return nil, err
		}
	}
	for _, message := range budget.Repair(&cfg.Engine) {
		slog.Warn(message)
	}
	if err = cfg.Save(path); err != nil {
		return nil, err
	}
	if err = os.Chmod(path, 0600); err != nil {
		return nil, err
	}
	cfg.ResolvePaths(o.root)
	if err := (maintenance.Pair{Engine: cfg.Engine.Path, Net: cfg.Engine.NNUE}).Recover(); err != nil {
		return nil, err
	}
	return cfg, nil
}
