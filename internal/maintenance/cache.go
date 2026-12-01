package maintenance

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
)

func validCache(path string, r Release) bool {
	if r.Digest == "" {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.Size() != r.Size {
		return false
	}
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return false
	}
	return hex.EncodeToString(h.Sum(nil)) == r.Digest
}

func (m *Manager) packageFile(ctx context.Context, stage string) error {
	cache := filepath.Join(m.options.Root, "engine-package.7z")
	target := filepath.Join(stage, "release.7z")
	if validCache(cache, m.release) {
		m.progress("官方 SHA-256 校验通过，复用已下载配套包")
		return copyAtomic(cache, target)
	}
	if err := download(ctx, m.release, target); err != nil {
		return err
	}
	// 仅保留一份通过校验的官方缓存，避免反复下载占用流量。
	_ = copyAtomic(target, cache)
	return nil
}
