package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"nantianmen/internal/db"

	"github.com/go-chi/chi/v5"
)

// ponytail: an empty DB must produce [] (never null) for list endpoints.
// json.Marshal(nil slice) == "null" → the desktop UI does `.length` / `.map` on
// these payloads → render throws → the whole view goes blank.
func TestListEndpointsReturnEmptyArrayNotNull(t *testing.T) {
	if err := db.Init(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatalf("db init: %v", err)
	}
	defer db.Close()
	r := chi.NewRouter()
	RegisterProviderRoutes(r)
	RegisterApikeyRoutes(r)

	for _, path := range []string{
		"/api/admin/providers",
		"/api/admin/api-keys",
		"/api/admin/api-keys/available-models",
	} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != 200 {
			t.Fatalf("%s: status %d", path, rec.Code)
		}
		body := rec.Body.String()
		if body == "null" {
			t.Fatalf("%s: body is null, want []", path)
		}
		var list []map[string]interface{}
		if err := json.Unmarshal([]byte(body), &list); err != nil {
			t.Fatalf("%s: body is not a JSON array (%v): %s", path, err, body)
		}
		if list == nil {
			t.Fatalf("%s: decoded to a nil slice, want an empty one: %s", path, body)
		}
		if len(list) != 0 {
			t.Fatalf("%s: expected empty list, got %v", path, list)
		}
	}
}
