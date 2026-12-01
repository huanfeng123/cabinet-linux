package config

import "testing"

func TestLinuxLightweightDefaults(t *testing.T) {
	e := DefaultEngine()
	if e.Path != "library/engine/pikafish" || e.HashMB != 128 || e.Threads != 1 || e.MoveTimeMS != 1000 {
		t.Fatalf("Linux lightweight defaults: %+v", e)
	}
}
