package diagnostics

import "testing"

func TestJournalIsBoundedAndSnapshotsIndependent(t *testing.T) {
	j := &Journal{}
	for i := 0; i < 100; i++ {
		j.Add("WARN", "message")
	}
	a := j.Events()
	if len(a) != 50 {
		t.Fatal(len(a))
	}
	a[0].Message = "changed"
	if j.Events()[0].Message == "changed" {
		t.Fatal("snapshot modified live history")
	}
}
