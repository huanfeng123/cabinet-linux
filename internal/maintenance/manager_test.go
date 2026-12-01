package maintenance

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSwapAndRollbackKeepsEngineAndNetTogether(t *testing.T) {
	root := t.TempDir()
	live := filepath.Join(root, "live")
	stage := filepath.Join(root, "stage")
	for _, d := range []string{live, stage} {
		if err := os.MkdirAll(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"pikafish", "pikafish.nnue"} {
		_ = os.WriteFile(filepath.Join(live, name), []byte("old-"+name), 0600)
		_ = os.WriteFile(filepath.Join(stage, name), []byte("new-"+name), 0600)
	}
	pair := Pair{Engine: filepath.Join(live, "pikafish"), Net: filepath.Join(live, "pikafish.nnue")}
	if err := pair.Install(stage); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{pair.Engine, pair.Net} {
		b, _ := os.ReadFile(p)
		if string(b) != "new-"+filepath.Base(p) {
			t.Fatal(string(b))
		}
	}
	if err := pair.Rollback(); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{pair.Engine, pair.Net} {
		b, _ := os.ReadFile(p)
		if string(b) != "old-"+filepath.Base(p) {
			t.Fatal(string(b))
		}
	}
}

func TestMissingNetDoesNotModifyLiveFiles(t *testing.T) {
	root := t.TempDir()
	p := Pair{Engine: filepath.Join(root, "engine"), Net: filepath.Join(root, "net")}
	_ = os.WriteFile(p.Engine, []byte("old"), 0600)
	_ = os.WriteFile(p.Net, []byte("old-net"), 0600)
	if err := p.Install(filepath.Join(root, "missing")); err == nil {
		t.Fatal("accepted missing pair")
	}
	b, _ := os.ReadFile(p.Engine)
	if string(b) != "old" {
		t.Fatal("old engine modified")
	}
}

func TestInterruptedUpdateRestoresCompletePair(t *testing.T) {
	root := t.TempDir()
	p := Pair{Engine: filepath.Join(root, "engine"), Net: filepath.Join(root, "net")}
	for _, path := range []string{p.Engine, p.Net} {
		_ = os.WriteFile(path, []byte("mixed"), 0600)
		_ = os.WriteFile(path+".previous", []byte("old"), 0600)
	}
	_ = os.WriteFile(p.Engine+".transaction", []byte("pending"), 0600)
	if err := p.Recover(); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{p.Engine, p.Net} {
		b, _ := os.ReadFile(path)
		if string(b) != "old" {
			t.Fatal(string(b))
		}
	}
}

func TestCacheRequiresOfficialDigestAndSize(t *testing.T) {
	p := filepath.Join(t.TempDir(), "archive")
	_ = os.WriteFile(p, []byte("test"), 0600)
	r := Release{Size: 4, Digest: "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"}
	if !validCache(p, r) {
		t.Fatal("valid official cache rejected")
	}
	r.Size = 5
	if validCache(p, r) {
		t.Fatal("wrong size accepted")
	}
	r.Size = 4
	r.Digest = ""
	if validCache(p, r) {
		t.Fatal("unverified cache accepted")
	}
}
