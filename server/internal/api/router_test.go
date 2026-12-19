package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"nantianmen/internal/conf"
	"nantianmen/internal/db"
	"nantianmen/internal/modelmap"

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

// ponytail: v0.6.0 — model lists display descending by model_name with the
// collation 0-9 < a-z < A-Z (uppercase ranks above lowercase, unlike ASCII).
func TestModelListSortOrder(t *testing.T) {
	names := []string{"qwen3-embedding-4b", "MiniMax-M3", "gpt-4o", "deepseek-v4", "3b-model", "text-embedding-3-large"}
	rows := make([]db.Row, 0, len(names))
	for _, n := range names {
		rows = append(rows, db.Row{"model_name": n})
	}
	got := sortModelsDesc(rows)
	want := []string{"MiniMax-M3", "text-embedding-3-large", "qwen3-embedding-4b", "gpt-4o", "deepseek-v4", "3b-model"}
	for i, w := range want {
		if db.Str(got[i]["model_name"]) != w {
			t.Fatalf("position %d: got %q, want %q (full: %v)", i, db.Str(got[i]["model_name"]), w, got)
		}
	}

	// uppercase must beat lowercase (ASCII would put "apple" first)
	up := sortModelsDesc([]db.Row{{"model_name": "apple"}, {"model_name": "Banana"}, {"model_name": "3b"}})
	if db.Str(up[0]["model_name"]) != "Banana" || db.Str(up[2]["model_name"]) != "3b" {
		t.Fatalf("collation 0-9 < a-z < A-Z broken: %v", up)
	}
}

// ponytail: v0.6.0 — an upstream 401 must carry "nantianmen":"upstream error" so
// clients can tell it apart from Nantianmen's own "invalid api key" 401.
func TestUpstream401GetsNantianmenMarker(t *testing.T) {
	if err := db.Init(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatalf("db init: %v", err)
	}
	defer db.Close()

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(401)
		w.Write([]byte(`{"error":{"message":"Authentication Fails"}}`))
	}))
	defer upstream.Close()

	db.Get().Run("INSERT INTO providers(id,name,protocol,base_url,api_key) VALUES (1,'ds','openai',?,'sk-upstream')", upstream.URL)
	db.Get().Run("INSERT INTO models(id,provider_id,model_name,is_default) VALUES (1,1,'deepseek-chat',1)")
	db.Get().Run("INSERT INTO api_keys(id,key,name) VALUES (1,'skm-test','xiaoqing')")
	db.Get().Run("INSERT INTO api_key_models(api_key_id, model_id) VALUES (1,1)")
	if err := modelmap.RebuildModelMap(); err != nil {
		t.Fatalf("rebuild modelmap: %v", err)
	}

	r := chi.NewRouter()
	RegisterLLMRoutes(r)
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions",
		strings.NewReader(`{"model":"ds_deepseek-chat","messages":[{"role":"user","content":"hi"}]}`))
	req.Header.Set("Authorization", "Bearer skm-test")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != 502 {
		t.Fatalf("status %d, want 502: %s", rec.Code, rec.Body.String())
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("body is not a JSON object: %s", rec.Body.String())
	}
	if got["nantianmen"] != "upstream error" {
		t.Fatalf("missing nantianmen marker: %v", got)
	}
	if !strings.Contains(got["error"], "upstream 401") {
		t.Fatalf("error does not name the upstream status: %v", got)
	}

	// x-api-key (Anthropic-style header used by the /v1/messages doc example) must authenticate too
	req2 := httptest.NewRequest(http.MethodPost, "/v1/chat/completions",
		strings.NewReader(`{"model":"ds_deepseek-chat","messages":[{"role":"user","content":"hi"}]}`))
	req2.Header.Set("x-api-key", "skm-test")
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, req2)
	if rec2.Code != 502 {
		t.Fatalf("x-api-key auth: status %d, want 502 (upstream 401): %s", rec2.Code, rec2.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"source":"upstream"`) {
		t.Fatalf("upstream error missing source=upstream: %s", rec.Body.String())
	}
}

// ponytail: v0.6.0 — errors produced by Nantianmen itself carry source=nantianmen
// and must NOT carry the upstream marker.
func TestLocalErrorSourceIsNantianmen(t *testing.T) {
	if err := db.Init(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatalf("db init: %v", err)
	}
	defer db.Close()
	r := chi.NewRouter()
	RegisterLLMRoutes(r)

	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(`{"model":"x"}`))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Fatalf("status %d, want 401: %s", rec.Code, rec.Body.String())
	}
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("body is not a JSON object: %s", rec.Body.String())
	}
	if got["source"] != "nantianmen" {
		t.Fatalf("missing source=nantianmen: %v", got)
	}
	if _, has := got["nantianmen"]; has {
		t.Fatalf("local error must not carry the upstream marker: %v", got)
	}
}

// ponytail: v0.6.0 — LAN sharing toggle: default off, PUT flips conf.lan_share.
func TestLanShareToggle(t *testing.T) {
	dir := t.TempDir()
	conf.SetPaths(filepath.Join(dir, "nantianmen-conf.json"), filepath.Join(dir, "test.db"))
	conf.LoadConf()
	if conf.GetConf().LanShare {
		t.Fatal("lan_share must default to false")
	}

	r := chi.NewRouter()
	RegisterAdminRoutes(r)
	get := func() map[string]interface{} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/admin/lan-share", nil))
		if rec.Code != 200 {
			t.Fatalf("GET lan-share: status %d", rec.Code)
		}
		var m map[string]interface{}
		json.Unmarshal(rec.Body.Bytes(), &m)
		return m
	}
	if get()["lan_share"] != false {
		t.Fatalf("default lan_share: %v", get())
	}

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/admin/lan-share", strings.NewReader(`{"lan_share":true}`)))
	if rec.Code != 200 {
		t.Fatalf("PUT lan-share: status %d: %s", rec.Code, rec.Body.String())
	}
	var put map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &put)
	if put["lan_share"] != true || put["restart_required"] != true {
		t.Fatalf("PUT response: %v", put)
	}
	if get()["lan_share"] != true || !conf.GetConf().LanShare {
		t.Fatalf("lan_share not persisted: %v", get())
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/admin/lan-share", strings.NewReader(`{"lan_share":"yes"}`)))
	if rec.Code != 400 {
		t.Fatalf("non-bool lan_share: status %d, want 400", rec.Code)
	}
}

// ponytail: v0.6.0 — localMode admin bypass must be loopback-only once LAN sharing is on.
func TestIsLoopbackRequest(t *testing.T) {
	cases := map[string]bool{
		"127.0.0.1:5555": true,
		"[::1]:5555":     true,
		"192.168.1.50:5555": false,
		"10.0.0.7:1234":  false,
	}
	for addr, want := range cases {
		req := httptest.NewRequest(http.MethodGet, "/api/admin/settings", nil)
		req.RemoteAddr = addr
		if got := isLoopbackRequest(req); got != want {
			t.Fatalf("%s: got %v, want %v", addr, got, want)
		}
	}
}
