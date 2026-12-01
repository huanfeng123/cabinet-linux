package webadmin

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTuneRequiresSameOriginAndRejectsUnsafe(t *testing.T) {
	calls := 0
	h, err := New(Options{PublicURL: "wss://example.com/ws", Token: "phone", Fingerprint: strings.Repeat("a", 64), Password: "admin", Tune: func(kind string, v int) error {
		calls++
		if v > 256 {
			return errors.New("Hash 上限 256MB")
		}
		return nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		origin, body string
		status       int
	}{{"", `{"kind":"hash","value":128}`, 403}, {"https://evil.example", `{"kind":"hash","value":128}`, 403}, {"https://example.com", `{"kind":"hash","value":1024}`, 400}, {"https://example.com", `{"kind":"hash","value":128}`, 200}, {"https://example.com", `{"kind":"hash","value":128} {}`, 400}} {
		r := httptest.NewRequest("POST", "https://example.com/api/tune", strings.NewReader(tc.body))
		r.SetBasicAuth("admin", "admin")
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Cabinet-Request", "1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatalf("%s: got %d want %d %s", tc.body, w.Code, tc.status, w.Body.String())
		}
	}
	if calls != 2 {
		t.Fatal("invalid requests reached tuner", calls)
	}
}
