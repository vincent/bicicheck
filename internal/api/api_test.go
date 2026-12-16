package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bicing-status/internal/store"
	"bicing-status/internal/token"
)

type env struct {
	api *API
	srv *httptest.Server
	st  *store.Store
	now time.Time
}

func setup(t *testing.T) *env {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	e := &env{st: st, now: time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)}
	a := &API{Store: st, Signer: token.NewSigner([]byte("0123456789abcdef0123456789abcdef")), Now: func() time.Time { return e.now }}
	e.api = a
	e.srv = httptest.NewServer(a.Routes())
	t.Cleanup(e.srv.Close)
	return e
}

func (e *env) post(t *testing.T, path, body string) (*http.Response, map[string]any) {
	t.Helper()
	res, err := http.Post(e.srv.URL+path, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var m map[string]any
	json.NewDecoder(res.Body).Decode(&m)
	return res, m
}

func (e *env) get(t *testing.T, path string) (*http.Response, map[string]any) {
	t.Helper()
	res, err := http.Get(e.srv.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var m map[string]any
	json.NewDecoder(res.Body).Decode(&m)
	return res, m
}

func TestScanCreatesBikeAndIssuesToken(t *testing.T) {
	e := setup(t)
	res, m := e.post(t, "/api/scan", `{"bike_id":"1234","device_id":"device-abcdef"}`)
	if res.StatusCode != 200 {
		t.Fatalf("status %d: %v", res.StatusCode, m)
	}
	if m["scan_token"] == "" || m["scan_token"] == nil {
		t.Error("no scan token")
	}
	st := m["status"].(map[string]any)
	if st["count"].(float64) != 0 || st["avg_score"] != nil {
		t.Errorf("fresh bike should have an empty status, got %v", st)
	}
	var n int
	e.st.DB().QueryRow(`SELECT COUNT(*) FROM scan_tokens`).Scan(&n)
	if n != 1 {
		t.Errorf("want 1 stored token, got %d", n)
	}
	// raw token must never be stored
	var h string
	e.st.DB().QueryRow(`SELECT token_hash FROM scan_tokens`).Scan(&h)
	if h == m["scan_token"] {
		t.Error("raw token stored in the database")
	}
}

func TestScanValidation(t *testing.T) {
	e := setup(t)
	for _, body := range []string{
		`{}`, `not json`,
		`{"bike_id":"../etc","device_id":"device-abcdef"}`,
		`{"bike_id":"1234","device_id":"x"}`,
		`{"bike_id":"` + strings.Repeat("9", 33) + `","device_id":"device-abcdef"}`,
	} {
		if res, _ := e.post(t, "/api/scan", body); res.StatusCode != 400 {
			t.Errorf("body %q: want 400, got %d", body, res.StatusCode)
		}
	}
}

func TestStatusSummary(t *testing.T) {
	e := setup(t)
	e.post(t, "/api/scan", `{"bike_id":"7","device_id":"device-abcdef"}`)
	ins := func(score int, comment string, age time.Duration, hidden int) {
		_, err := e.st.DB().Exec(`INSERT INTO reports(bike_id, score, comment, hidden, created_at) VALUES ('7', ?, ?, ?, ?)`,
			score, comment, hidden, e.now.Add(-age).Unix())
		if err != nil {
			t.Fatal(err)
		}
	}
	ins(5, "great", time.Hour, 0)
	ins(3, "", 2*time.Hour, 0)
	ins(1, "spam", time.Hour, 1)          // hidden: ignored
	ins(1, "ancient", 40*24*time.Hour, 0) // outside window: ignored

	_, m := e.get(t, "/api/bikes/7/status")
	st := m["status"].(map[string]any)
	if st["count"].(float64) != 2 || st["avg_score"].(float64) != 4 {
		t.Errorf("want count 2 avg 4, got %v", st)
	}
	if got := int64(st["last_at"].(float64)); got != e.now.Add(-time.Hour).Unix() {
		t.Errorf("last_at = %d", got)
	}
	c := st["recent_comments"].([]any)
	if len(c) != 1 || c[0] != "great" {
		t.Errorf("comments = %v", c)
	}
}

func TestStatusLimitsToLastTen(t *testing.T) {
	e := setup(t)
	e.post(t, "/api/scan", `{"bike_id":"8","device_id":"device-abcdef"}`)
	for i := 0; i < 12; i++ {
		score := 1
		if i >= 2 { // the 10 newest are 5s, the 2 oldest are 1s
			score = 5
		}
		e.st.DB().Exec(`INSERT INTO reports(bike_id, score, created_at) VALUES ('8', ?, ?)`,
			score, e.now.Add(-time.Duration(12-i)*time.Hour).Unix())
	}
	_, m := e.get(t, "/api/bikes/8/status")
	st := m["status"].(map[string]any)
	if st["count"].(float64) != 10 || st["avg_score"].(float64) != 5 {
		t.Errorf("want last 10 only, got %v", st)
	}
}

func TestStatusUnknownAndInvalid(t *testing.T) {
	e := setup(t)
	if res, _ := e.get(t, "/api/bikes/999/status"); res.StatusCode != 404 {
		t.Errorf("unknown bike: got %d", res.StatusCode)
	}
	if res, _ := e.get(t, "/api/bikes/a%20b/status"); res.StatusCode != 400 {
		t.Errorf("invalid id: got %d", res.StatusCode)
	}
}

func TestHealth(t *testing.T) {
	e := setup(t)
	res, err := http.Get(e.srv.URL + "/healthz")
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("healthz: %v %v", err, res)
	}
}
