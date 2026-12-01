package maintenance

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type Release struct {
	Version, URL, Digest string
	Size                 int64
}

var officialClient = &http.Client{Timeout: 8 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
	if len(via) > 8 || !officialHost(r.URL) {
		return fmt.Errorf("不允许的下载跳转")
	}
	return nil
}}

func officialHost(u *url.URL) bool {
	return u.Scheme == "https" && (u.Hostname() == "api.github.com" || u.Hostname() == "github.com" || strings.HasSuffix(u.Hostname(), ".githubusercontent.com"))
}

func Latest(ctx context.Context) (Release, error) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/repos/official-pikafish/Pikafish/releases/latest", nil)
	req.Header.Set("User-Agent", "cabinet-linux")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := officialClient.Do(req)
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return Release{}, fmt.Errorf("GitHub 返回 %d，请稍后重试", resp.StatusCode)
	}
	var data struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Size   int64  `json:"size"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&data); err != nil {
		return Release{}, err
	}
	for _, a := range data.Assets {
		if !strings.HasSuffix(a.Name, ".7z") {
			continue
		}
		u, err := url.Parse(a.URL)
		if err != nil || !officialHost(u) || !strings.HasPrefix(u.Path, "/official-pikafish/Pikafish/releases/download/") {
			continue
		}
		if a.Size <= 0 || a.Size > 256<<20 {
			return Release{}, fmt.Errorf("官方包大小超出限制")
		}
		return Release{Version: data.Tag, URL: a.URL, Size: a.Size, Digest: strings.TrimPrefix(a.Digest, "sha256:")}, nil
	}
	return Release{}, fmt.Errorf("该官方版本没有可用的配套 7z 包")
}

func download(ctx context.Context, r Release, path string) error {
	u, err := url.Parse(r.URL)
	if err != nil || !officialHost(u) {
		return fmt.Errorf("无效官方地址")
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", r.URL, nil)
	resp, err := officialClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("下载失败 HTTP %d", resp.StatusCode)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, r.Size+1))
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if n != r.Size {
		return fmt.Errorf("下载大小不一致")
	}
	if r.Digest != "" && hex.EncodeToString(h.Sum(nil)) != r.Digest {
		return fmt.Errorf("SHA-256 校验失败")
	}
	return nil
}
