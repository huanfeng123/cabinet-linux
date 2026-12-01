package webadmin

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestPairingAndroidContract(t *testing.T) {
	o := Options{PublicURL: "wss://example.com:9527/ws", Token: "a+b&c", Fingerprint: strings.Repeat("a", 64), Password: "secret"}
	u, err := url.Parse(PairingURL(o))
	if err != nil {
		t.Fatal(err)
	}
	if u.Scheme != "cabinet" || u.Host != "connect" {
		t.Fatal(u)
	}
	for k, want := range map[string]string{"u": o.PublicURL, "k": o.Token, "f": o.Fingerprint} {
		if u.Query().Get(k) != want {
			t.Errorf("%s does not round trip", k)
		}
	}
}

func TestProtectedEndpoints(t *testing.T) {
	h, err := New(Options{PublicURL: "wss://example.com:9527/ws", Token: "phone-secret", Fingerprint: strings.Repeat("a", 64), Password: "admin-secret"})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/", "/qr.png", "/api/status"} {
		t.Run(path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
			if w.Code != http.StatusUnauthorized || strings.Contains(w.Body.String(), "phone-secret") {
				t.Fatalf("unprotected: %d", w.Code)
			}
			r := httptest.NewRequest("GET", path, nil)
			r.SetBasicAuth("admin", "admin-secret")
			w = httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != http.StatusOK {
				t.Fatalf("authenticated: %d", w.Code)
			}
			if w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("sensitive response cached")
			}
			if path == "/qr.png" && !bytes.HasPrefix(w.Body.Bytes(), []byte("\x89PNG\r\n\x1a\n")) {
				t.Fatal("not PNG")
			}
		})
	}
}

func TestRejectInvalidOptions(t *testing.T) {
	good := Options{PublicURL: "wss://example.com/ws", Token: "phone", Fingerprint: strings.Repeat("a", 64), Password: "admin"}
	for _, field := range []string{"password", "url", "token", "fingerprint"} {
		o := good
		switch field {
		case "password":
			o.Password = ""
		case "url":
			o.PublicURL = "http://example.com/ws"
		case "token":
			o.Token = ""
		case "fingerprint":
			o.Fingerprint = "bad"
		}
		if _, err := New(o); err == nil {
			t.Errorf("accepted invalid %s", field)
		}
	}
}
