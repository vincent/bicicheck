package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"bicing-status/internal/ratelimit"
	"bicing-status/internal/store"
)

// --- naming ----------------------------------------------------------------

func putName(t *testing.T, e *env, bike, tok, device, name string) *http.Response {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"name": name, "scan_token": tok, "device_id": device})
	req, _ := http.NewRequest("PUT", e.srv.URL+"/api/bikes/"+bike+"/name", strings.NewReader(string(body)))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res
}

func TestNameFirstWriterWins(t *testing.T) {
	e := setup(t)
	tok := scanTok(t, e, "9", dev)
	if res := putName(t, e, "9", tok, dev, "  Red   Rocket "); res.StatusCode != 200 {
		t.Fatalf("first name: %d", res.StatusCode)
	}
	tok2 := scanTok(t, e, "9", "other-device-1")
	if res := putName(t, e, "9", tok2, "other-device-1", "Blue Thing"); res.StatusCode != http.StatusConflict {
		t.Errorf("second name: got %d, want 409", res.StatusCode)
	}
	_, m := e.get(t, "/api/bikes/9/status")
	if n := m["bike"].(map[string]any)["name"]; n != "Red Rocket" {
		t.Errorf("name = %v", n)
	}
}

func TestNameNeedsMatchingScan(t *testing.T) {
	e := setup(t)
	tok := scanTok(t, e, "9", dev)
	scanTok(t, e, "10", dev)
	if res := putName(t, e, "10", tok, dev, "Sneaky"); res.StatusCode != 403 {
		t.Errorf("token for another bike: %d", res.StatusCode)
	}
	if res := putName(t, e, "9", tok, "someone-else-9", "Sneaky"); res.StatusCode != 403 {
		t.Errorf("token from another device: %d", res.StatusCode)
	}
	if res := putName(t, e, "9", "", dev, "Sneaky"); res.StatusCode != 403 {
		t.Errorf("no token: %d", res.StatusCode)
	}
	e.now = e.now.Add(3 * time.Hour)
	if res := putName(t, e, "9", tok, dev, "Late"); res.StatusCode != http.StatusGone {
		t.Errorf("expired token: %d", res.StatusCode)
	}
}

func TestCleanName(t *testing.T) {
	for _, ok := range []string{"Red Rocket", "Bici 42", "O'Neil", "Flecha-Roja", "Ñandú", "ab"} {
		if _, err := cleanName(ok, nil); err != nil {
			t.Errorf("%q rejected: %v", ok, err)
		}
	}
	long := strings.Repeat("a", 31)
	for _, bad := range []string{"", "a", "  ", long, "<script>", "x\x00y", "Bike 😀", "!!", "F.u-c k", "fuck", "SH1T", "my_mierda", "Hitler"} {
		if _, err := cleanName(bad, nil); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if _, err := cleanName("Banana", []string{"nana"}); err == nil {
		t.Error("extra blocklist ignored")
	}
}

// --- rate limiting ---------------------------------------------------------

func TestScanIsRateLimited(t *testing.T) {
	e := setup(t)
	e.api.Limiter = ratelimit.New()
	var last int
	for i := 0; i < ruleScan.Max+1; i++ {
		res, _ := e.post(t, "/api/scan", `{"bike_id":"1","device_id":"device-abcdef"}`)
		last = res.StatusCode
	}
	if last != http.StatusTooManyRequests {
		t.Errorf("request %d: got %d, want 429", ruleScan.Max+1, last)
	}
}

func TestRateLimitedReportsStill204AndAreCounted(t *testing.T) {
	e := setup(t)
	e.api.Limiter = ratelimit.New()
	for i := 0; i < ruleReport.Max+3; i++ {
		send(t, e, "nope", dev, 3, "") // send() asserts 204 every time
	}
	var n int
	e.st.DB().QueryRow(`SELECT COALESCE(SUM(count),0) FROM drops WHERE reason = 'rate_limited'`).Scan(&n)
	if n != 3 {
		t.Errorf("rate_limited drops = %d, want 3", n)
	}
}

func TestDropsAreCountedAnonymously(t *testing.T) {
	e := setup(t)
	tok := scanTok(t, e, "1", dev)
	send(t, e, tok, dev, 5, "") // too early
	e.now = e.now.Add(11 * time.Minute)
	send(t, e, tok, dev, 5, "")
	send(t, e, tok, dev, 5, "") // replay
	got := map[string]int{}
	stats, _ := e.st.DropStats(e.now, 7)
	for _, d := range stats {
		got[d.Reason] = d.Count
	}
	if got[store.TooEarly] != 1 || got[store.TokenUsed] != 1 {
		t.Errorf("drops = %v", got)
	}
	rows, _ := e.st.DB().Query(`SELECT * FROM drops LIMIT 1`)
	cols, _ := rows.Columns()
	rows.Close()
	if strings.Join(cols, ",") != "reason,day,count" {
		t.Errorf("drops table must hold no identifiers, columns = %v", cols)
	}
}

// --- cleanup ---------------------------------------------------------------

func TestCleanupHonoursRetention(t *testing.T) {
	e := setup(t)
	tok := scanTok(t, e, "1", dev)
	e.now = e.now.Add(11 * time.Minute)
	send(t, e, tok, dev, 4, "keep me")
	e.st.RecordDrop("x", e.now)

	count := func(table string) (n int) {
		e.st.DB().QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n)
		return
	}
	res, err := e.st.Cleanup(e.now.Add(47*time.Hour), store.DefaultRetention)
	if err != nil || res.Tokens != 0 || res.Guards != 0 {
		t.Fatalf("nothing is 2 days old yet: %+v %v", res, err)
	}
	res, _ = e.st.Cleanup(e.now.Add(49*time.Hour), store.DefaultRetention)
	if res.Tokens != 1 || res.Guards != 1 || count("scan_tokens") != 0 || count("report_guard") != 0 {
		t.Errorf("fingerprints should be gone after 2 days: %+v", res)
	}
	if count("reports") != 1 {
		t.Error("the report itself must outlive the fingerprints")
	}
	res, _ = e.st.Cleanup(e.now.Add(91*24*time.Hour), store.DefaultRetention)
	if res.Reports != 1 || res.Drops != 1 || count("reports") != 0 || count("drops") != 0 {
		t.Errorf("old reports/drops should be gone: %+v", res)
	}
}

// --- admin -----------------------------------------------------------------

type adminReq struct {
	method, path, user, pass string
	form                     url.Values
	header                   map[string]string
}

func (e *env) admin(t *testing.T, q adminReq) (*http.Response, string) {
	t.Helper()
	var body io.Reader
	if q.form != nil {
		body = strings.NewReader(q.form.Encode())
	}
	req, _ := http.NewRequest(q.method, e.srv.URL+q.path, body)
	if q.form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if q.user != "" || q.pass != "" {
		req.SetBasicAuth(q.user, q.pass)
	}
	for k, v := range q.header {
		req.Header.Set(k, v)
	}
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, string(b)
}

func TestAdminDisabledWithoutPassword(t *testing.T) {
	e := setup(t)
	if res, _ := e.admin(t, adminReq{method: "GET", path: "/admin", user: "admin", pass: ""}); res.StatusCode != 404 {
		t.Errorf("got %d", res.StatusCode)
	}
}

func TestAdminAuth(t *testing.T) {
	e := setup(t)
	e.api.AdminPassword = "s3cret-pass"
	for _, c := range [][2]string{{"", ""}, {"admin", "wrong"}, {"root", "s3cret-pass"}} {
		res, _ := e.admin(t, adminReq{method: "GET", path: "/admin", user: c[0], pass: c[1]})
		if res.StatusCode != 401 || res.Header.Get("WWW-Authenticate") == "" {
			t.Errorf("%v: got %d", c, res.StatusCode)
		}
	}
	res, body := e.admin(t, adminReq{method: "GET", path: "/admin", user: "admin", pass: "s3cret-pass"})
	if res.StatusCode != 200 || !strings.Contains(body, "Latest reports") || res.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("admin page: %d %q", res.StatusCode, res.Header.Get("Cache-Control"))
	}
}

func TestAdminBruteForceIsThrottled(t *testing.T) {
	e := setup(t)
	e.api.AdminPassword = "s3cret-pass"
	e.api.Limiter = ratelimit.New()
	for i := 0; i < ruleAdminFail.Max; i++ {
		e.admin(t, adminReq{method: "GET", path: "/admin", user: "admin", pass: "guess"})
	}
	if res, _ := e.admin(t, adminReq{method: "GET", path: "/admin", user: "admin", pass: "guess"}); res.StatusCode != 429 {
		t.Errorf("got %d, want 429", res.StatusCode)
	}
	// The right password still works: only failures are counted.
	if res, _ := e.admin(t, adminReq{method: "GET", path: "/admin", user: "admin", pass: "s3cret-pass"}); res.StatusCode != 200 {
		t.Errorf("correct password blocked: %d", res.StatusCode)
	}
}

func TestAdminHideAndRename(t *testing.T) {
	e := setup(t)
	e.api.AdminPassword = "s3cret-pass"
	tok := scanTok(t, e, "7", dev)
	e.now = e.now.Add(11 * time.Minute)
	send(t, e, tok, dev, 1, `<img src=x onerror=alert(1)>`)

	_, page := e.admin(t, adminReq{method: "GET", path: "/admin", user: "admin", pass: "s3cret-pass"})
	if strings.Contains(page, "<img") || !strings.Contains(page, "&lt;img") {
		t.Error("comment was not escaped in the admin page")
	}
	csrf := e.api.csrfToken()
	post := func(path string, f url.Values, h map[string]string) *http.Response {
		f.Set("csrf", csrf)
		res, _ := e.admin(t, adminReq{method: "POST", path: path, user: "admin", pass: "s3cret-pass", form: f, header: h})
		return res
	}

	if res := post("/admin/reports/1/hidden", url.Values{"hidden": {"1"}}, nil); res.StatusCode != http.StatusSeeOther {
		t.Fatalf("hide: %d", res.StatusCode)
	}
	_, m := e.get(t, "/api/bikes/7/status")
	if m["status"].(map[string]any)["count"].(float64) != 0 {
		t.Error("hidden report still counted in the public status")
	}
	post("/admin/reports/1/hidden", url.Values{"hidden": {"0"}}, nil)
	_, m = e.get(t, "/api/bikes/7/status")
	if m["status"].(map[string]any)["count"].(float64) != 1 {
		t.Error("unhide did not restore the report")
	}

	post("/admin/bikes/rename", url.Values{"bike": {"7"}, "name": {"Admin Pick"}}, nil)
	_, m = e.get(t, "/api/bikes/7/status")
	if m["bike"].(map[string]any)["name"] != "Admin Pick" {
		t.Errorf("rename: %v", m["bike"])
	}
	post("/admin/bikes/rename", url.Values{"bike": {"7"}, "name": {""}}, nil)
	_, m = e.get(t, "/api/bikes/7/status")
	if m["bike"].(map[string]any)["name"] != nil {
		t.Error("empty name should clear it")
	}
	if res := post("/admin/bikes/rename", url.Values{"bike": {"404"}, "name": {"x"}}, nil); res.StatusCode != 404 {
		t.Errorf("unknown bike: %d", res.StatusCode)
	}
}

func TestAdminPostNeedsCSRFAndSameSite(t *testing.T) {
	e := setup(t)
	e.api.AdminPassword = "s3cret-pass"
	tok := scanTok(t, e, "7", dev)
	e.now = e.now.Add(11 * time.Minute)
	send(t, e, tok, dev, 5, "")
	try := func(f url.Values, h map[string]string) int {
		res, _ := e.admin(t, adminReq{method: "POST", path: "/admin/reports/1/hidden", user: "admin", pass: "s3cret-pass", form: f, header: h})
		return res.StatusCode
	}
	if c := try(url.Values{"hidden": {"1"}}, nil); c != 403 {
		t.Errorf("missing csrf: %d", c)
	}
	if c := try(url.Values{"hidden": {"1"}, "csrf": {"forged"}}, nil); c != 403 {
		t.Errorf("bad csrf: %d", c)
	}
	good := url.Values{"hidden": {"1"}, "csrf": {e.api.csrfToken()}}
	if c := try(good, map[string]string{"Sec-Fetch-Site": "cross-site"}); c != 403 {
		t.Errorf("cross-site: %d", c)
	}
	var hidden int
	e.st.DB().QueryRow(`SELECT hidden FROM reports WHERE id = 1`).Scan(&hidden)
	if hidden != 0 {
		t.Error("a refused request still modified data")
	}
	if c := try(good, map[string]string{"Sec-Fetch-Site": "same-origin"}); c != http.StatusSeeOther {
		t.Errorf("legit request: %d", c)
	}
}
