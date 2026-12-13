package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gorilla/mux"
)

func TestUnknownAPIRequestsGet404NotTheWebPage(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>app</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := mux.NewRouter()
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/thing", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) }).Methods("GET")
	r.PathPrefix("/").Handler(spaHandler{staticDir: dir})

	for _, tc := range []struct {
		method, path string
		code         int
	}{
		{"GET", "/api/thing", 200},
		{"PUT", "/api/thing", 404},   // wrong method
		{"GET", "/api/nothing", 404}, // unknown path
		{"GET", "/api", 404},
		{"GET", "/apiary", 200},    // not the API: the web app's routing
		{"GET", "/some/page", 200}, // SPA fallback still works
	} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != tc.code {
			t.Errorf("%s %s = %d, want %d", tc.method, tc.path, rec.Code, tc.code)
		}
	}
}
