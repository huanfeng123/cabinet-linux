package maintenance

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type Pair struct{ Engine, Net string }

func copyAtomic(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.CreateTemp(filepath.Dir(dst), ".cabinet-copy-")
	if err != nil {
		return err
	}
	name := out.Name()
	defer os.Remove(name)
	if _, err = io.Copy(out, in); err == nil {
		err = out.Chmod(info.Mode().Perm())
	}
	if err == nil {
		err = out.Sync()
	}
	closeErr := out.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(name, dst)
}

func (p Pair) Install(stage string) error {
	files := [][2]string{{filepath.Join(stage, "pikafish"), p.Engine}, {filepath.Join(stage, "pikafish.nnue"), p.Net}}
	for _, f := range files {
		if _, err := os.Stat(f[0]); err != nil {
			return err
		}
	}
	_ = os.Remove(p.Engine + ".previous.complete")
	for _, f := range files {
		if err := copyAtomic(f[1], f[1]+".previous"); err != nil {
			return err
		}
	}
	if err := os.WriteFile(p.Engine+".previous.complete", []byte("complete"), 0600); err != nil {
		return err
	}
	if err := os.WriteFile(p.Engine+".transaction", []byte("pending"), 0600); err != nil {
		return err
	}
	for _, f := range files {
		if err := copyAtomic(f[0], f[1]); err != nil {
			_ = p.Recover()
			return err
		}
	}
	return os.Remove(p.Engine + ".transaction")
}

// Recover 在更新中途断电时恢复完整旧配套，不使用混合版本。
func (p Pair) Recover() error {
	if _, err := os.Stat(p.Engine + ".transaction"); os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	for _, path := range []string{p.Engine, p.Net} {
		if err := copyAtomic(path+".previous", path); err != nil {
			return fmt.Errorf("恢复旧引擎失败: %w", err)
		}
	}
	return os.Remove(p.Engine + ".transaction")
}

func (p Pair) CanRollback() bool {
	if _, err := os.Stat(p.Engine + ".previous.complete"); err != nil {
		return false
	}
	for _, path := range []string{p.Engine, p.Net} {
		if _, err := os.Stat(path + ".previous"); err != nil {
			return false
		}
	}
	return true
}

func (p Pair) Rollback() error {
	if !p.CanRollback() {
		return fmt.Errorf("没有完整的上一版本")
	}
	stage, err := os.MkdirTemp(filepath.Dir(p.Engine), ".rollback-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err = copyAtomic(p.Engine+".previous", filepath.Join(stage, "pikafish")); err != nil {
		return err
	}
	if err = copyAtomic(p.Net+".previous", filepath.Join(stage, "pikafish.nnue")); err != nil {
		return err
	}
	return p.Install(stage)
}
