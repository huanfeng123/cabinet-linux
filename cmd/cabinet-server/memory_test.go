package main

import "testing"

func TestServiceMemoryLimit(t *testing.T) {
	for _, test := range []struct{ memory, want int64 }{{256, 32}, {512, 64}, {1024, 128}, {8192, 128}} {
		if got := serviceMemoryLimit(test.memory); got != test.want<<20 {
			t.Fatalf("memory %d got %d", test.memory, got)
		}
	}
}
