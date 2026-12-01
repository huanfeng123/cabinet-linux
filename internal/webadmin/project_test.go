package webadmin

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProjectLinksOnAuthenticatedDashboard(t *testing.T) {
	h, err := New(Options{PublicURL: "wss://example.com/ws", Token: "phone", Fingerprint: strings.Repeat("a", 64), Password: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.SetBasicAuth("admin", "admin")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	for _, text := range []string{"内阁 Linux", "https://github.com/huanfeng123/cabinet-linux", "/releases/latest", "/blob/master/docs/linux-server.md", "自行部署"} {
		if !strings.Contains(w.Body.String(), text) {
			t.Errorf("dashboard missing %q", text)
		}
	}
}
