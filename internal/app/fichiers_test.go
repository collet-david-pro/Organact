package app

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"organact/internal/store"
)

func TestMiddleware(t *testing.T) {
	root := t.TempDir()
	st, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	a := &App{baseDir: root, st: st}
	_ = os.WriteFile(filepath.Join(root, "doc.pdf"), []byte("%PDF-1.4 fictif"), 0o644)
	d := &store.Document{Role: store.RoleAutre, Chemin: "doc.pdf", SHA256: "x", FichierModifieLe: "2026-01-01 00:00:00"}
	if err := store.InsertDocument(st.DB(), d, ""); err != nil {
		t.Fatal(err)
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(299) })
	h := Middleware(a)(next)
	cases := map[string]int{
		"/index.html":                      299, // laissé à l'interface
		"/organact-fichiers/doc/1":         200,
		"/organact-fichiers/doc/2":         404,
		"/organact-fichiers/doc/../../etc": 404,
		"/organact-fichiers/inconnu/1":     404,
		"/organact-fichiers/signature/1":   404,
	}
	for path, want := range cases {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != want {
			t.Errorf("%s : %d, attendu %d", path, rec.Code, want)
		}
	}
}
