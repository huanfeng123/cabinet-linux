package resourcebudget

import (
	"cabinet/internal/config"
	"errors"
	"testing"
)

func TestContainerLimitsOverrideHost(t *testing.T) {
	files := map[string]string{"/proc/meminfo": "MemTotal: 8388608 kB\n", "/sys/fs/cgroup/memory.max": "536870912", "/sys/fs/cgroup/cpu.max": "100000 100000"}
	b := Detect(func(p string) ([]byte, error) {
		v, ok := files[p]
		if !ok {
			return nil, errors.New("missing")
		}
		return []byte(v), nil
	}, 8)
	if b.MemoryMB != 512 || b.MaxHashMB != 256 || b.MaxThreads != 1 {
		t.Fatal(b)
	}
	for _, v := range []int{512, 1024, 10240} {
		if _, msg := b.Normalize("hash", v); msg == "" {
			t.Fatalf("accepted %d MB", v)
		}
	}
	if v, msg := b.Normalize("hash", 0); msg != "" || v != 128 {
		t.Fatal(v, msg)
	}
	if v, msg := b.Normalize("threads", 0); msg != "" || v != 1 {
		t.Fatal(v, msg)
	}
}

func TestRepairPersistedUnsafeConfig(t *testing.T) {
	b := Limits{MemoryMB: 512, MaxHashMB: 256, MaxThreads: 1}
	c := config.Default()
	c.Engine.HashMB = 1024
	c.Engine.Threads = 32
	warnings := b.Repair(&c.Engine)
	if c.Engine.HashMB != 128 || c.Engine.Threads != 1 || len(warnings) != 2 {
		t.Fatal(c.Engine, warnings)
	}
}

func TestSmallLegacyContainerAndBareHost(t *testing.T) {
	files := map[string]string{"/proc/meminfo": "MemTotal: 2097152 kB\nMemAvailable: 524288 kB\n", "/sys/fs/cgroup/memory/memory.limit_in_bytes": "268435456", "/sys/fs/cgroup/cpu/cpu.cfs_quota_us": "100000", "/sys/fs/cgroup/cpu/cpu.cfs_period_us": "100000"}
	read := func(p string) ([]byte, error) {
		v, ok := files[p]
		if !ok {
			return nil, errors.New("missing")
		}
		return []byte(v), nil
	}
	b := Detect(read, 8)
	if b.MemoryMB != 256 || b.MaxHashMB != 64 || b.MaxThreads != 1 {
		t.Fatal(b)
	}
	delete(files, "/sys/fs/cgroup/memory/memory.limit_in_bytes")
	b = Detect(read, 8)
	if b.MemoryMB != 512 {
		t.Fatal("bare host ignored available memory", b)
	}
}
