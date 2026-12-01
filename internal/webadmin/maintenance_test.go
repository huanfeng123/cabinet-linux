package webadmin

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUploadAndMaintenanceProtected(t *testing.T) {
	calls := 0
	o := Options{PublicURL: "wss://example.com/ws", Token: "t", Fingerprint: strings.Repeat("a", 64), Password: "p", ImportBook: func(name string, r io.Reader) error {
		calls++
		b, _ := io.ReadAll(r)
		if name != "test.obk" || string(b) != "content" {
			t.Fatal(name, string(b))
		}
		return nil
	}}
	h, err := New(o)
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	f, _ := mw.CreateFormFile("book", "test.obk")
	_, _ = f.Write([]byte("content"))
	_ = mw.Close()
	r := httptest.NewRequest("POST", "https://example.com/api/books/import", &body)
	r.SetBasicAuth("admin", "p")
	r.Header.Set("Origin", "https://example.com")
	r.Header.Set("X-Cabinet-Request", "1")
	r.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || calls != 1 {
		t.Fatal(w.Code, w.Body.String())
	}
	for _, name := range []string{"../escape.obk", `x\escape.obk`, "test.zip", "..obk"} {
		if ValidBookName(name) {
			t.Fatal("unsafe name", name)
		}
	}
	for _, path := range []string{"/app.js", "/style.css", "/api/engine/install", "/api/books/import"} {
		w = httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 401 {
			t.Fatal("unprotected", path)
		}
	}
}
