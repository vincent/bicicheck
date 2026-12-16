package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

const dev = "device-abcdef"

func scanTok(t *testing.T, e *env, bike, device string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"bike_id": bike, "device_id": device})
	_, m := e.post(t, "/api/scan", string(body))
	tok, _ := m["scan_token"].(string)
	if tok == "" {
		t.Fatalf("no token: %v", m)
	}
	return tok
}

// send posts a report and asserts the always-204 contract.
func send(t *testing.T, e *env, tok, device string, score int, comment string) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"scan_token": tok, "device_id": device, "score": score, "comment": comment})
	res, _ := e.post(t, "/api/reports", string(body))
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("report must always return 204, got %d", res.StatusCode)
	}
}

func count(t *testing.T, e *env, bike string) int {
	t.Helper()
	var n int
	e.st.DB().QueryRow(`SELECT COUNT(*) FROM reports WHERE bike_id = ?`, bike).Scan(&n)
	return n
}

func TestReportSavedAfterDelay(t *testing.T) {
	e := setup(t)
	tok := scanTok(t, e, "100", dev)
	e.now = e.now.Add(11 * time.Minute)
	send(t, e, tok, dev, 4, "  squeaky\nbrakes  ")
	if count(t, e, "100") != 1 {
		t.Fatal("report not saved")
	}
	var c string
	e.st.DB().QueryRow(`SELECT comment FROM reports`).Scan(&c)
	if c != "squeaky brakes" {
		t.Errorf("comment = %q", c)
	}
	_, m := e.get(t, "/api/bikes/100/status")
	if m["status"].(map[string]any)["avg_score"].(float64) != 4 {
		t.Errorf("status not updated: %v", m)
	}
}

func TestReportWindow(t *testing.T) {
	e := setup(t)
	early := scanTok(t, e, "1", dev)
	e.now = e.now.Add(9 * time.Minute)
	send(t, e, early, dev, 5, "")
	if count(t, e, "1") != 0 {
		t.Error("report accepted before the delay")
	}
	// A too-early attempt must not burn the token.
	e.now = e.now.Add(2 * time.Minute)
	send(t, e, early, dev, 5, "")
	if count(t, e, "1") != 1 {
		t.Error("token should still work once the delay has passed")
	}

	late := scanTok(t, e, "2", dev)
	e.now = e.now.Add(3 * time.Hour)
	send(t, e, late, dev, 5, "")
	if count(t, e, "2") != 0 {
		t.Error("report accepted after the token expired")
	}
}

func TestTokenIsSingleUse(t *testing.T) {
	e := setup(t)
	tok := scanTok(t, e, "1", dev)
	e.now = e.now.Add(15 * time.Minute)
	send(t, e, tok, dev, 5, "")
	send(t, e, tok, dev, 1, "replay")
	if count(t, e, "1") != 1 {
		t.Errorf("want 1 report, got %d", count(t, e, "1"))
	}
}

func TestSecondReportFromSameDeviceIgnored(t *testing.T) {
	e := setup(t)
	t1 := scanTok(t, e, "1", dev)
	e.now = e.now.Add(15 * time.Minute)
	send(t, e, t1, dev, 5, "")

	t2 := scanTok(t, e, "1", dev) // fresh scan, fresh token, same bike + device
	e.now = e.now.Add(15 * time.Minute)
	send(t, e, t2, dev, 1, "troll")
	if count(t, e, "1") != 1 {
		t.Fatalf("duplicate saved: %d", count(t, e, "1"))
	}

	// Same device, different bike: fine.
	t3 := scanTok(t, e, "2", dev)
	e.now = e.now.Add(15 * time.Minute)
	send(t, e, t3, dev, 3, "")
	if count(t, e, "2") != 1 {
		t.Error("a different bike should accept a report")
	}

	// Another device on the same bike: fine.
	t4 := scanTok(t, e, "1", "other-device-1")
	e.now = e.now.Add(15 * time.Minute)
	send(t, e, t4, "other-device-1", 2, "")
	if count(t, e, "1") != 2 {
		t.Error("another device should accept a report")
	}
}

func TestDeviceMemoryExpiresAfterTwoDays(t *testing.T) {
	e := setup(t)
	t1 := scanTok(t, e, "1", dev)
	e.now = e.now.Add(15 * time.Minute)
	send(t, e, t1, dev, 5, "")

	e.now = e.now.Add(49 * time.Hour) // no cleanup job has run: expiry must not depend on it
	t2 := scanTok(t, e, "1", dev)
	e.now = e.now.Add(15 * time.Minute)
	send(t, e, t2, dev, 4, "")
	if count(t, e, "1") != 2 {
		t.Errorf("device should be forgotten after 2 days, reports = %d", count(t, e, "1"))
	}
}

func TestReportRejectsForgeries(t *testing.T) {
	e := setup(t)
	tok := scanTok(t, e, "1", dev)
	e.now = e.now.Add(15 * time.Minute)

	send(t, e, tok, "someone-else-9", 5, "") // token stolen by another device
	send(t, e, tok+"x", dev, 5, "")          // tampered
	send(t, e, "", dev, 5, "")               // never scanned
	send(t, e, "AAAA.BBBB", dev, 5, "")      // made up
	for _, s := range []int{0, 6, -1} {      // out-of-range scores
		send(t, e, tok, dev, s, "")
	}
	if count(t, e, "1") != 0 {
		t.Fatal("a forged or invalid report was saved")
	}
	// None of those attempts may have burned the real token.
	send(t, e, tok, dev, 5, "")
	if count(t, e, "1") != 1 {
		t.Error("legit report failed after forgery attempts")
	}
}

func TestReportMalformedBodyStill204(t *testing.T) {
	e := setup(t)
	for _, b := range []string{"", "not json", `{"score":"x"}`, strings.Repeat("a", 20000)} {
		res, _ := e.post(t, "/api/reports", b)
		if res.StatusCode != http.StatusNoContent {
			t.Errorf("body %.10q: got %d", b, res.StatusCode)
		}
	}
}

func TestCommentSanitised(t *testing.T) {
	if got := cleanComment("a\x00b\u202e\x07 c"); got != "ab c" {
		t.Errorf("control/bidi chars not stripped: %q", got)
	}
	long := strings.Repeat("é", 800)
	if n := len([]rune(cleanComment(long))); n != MaxCommentRunes {
		t.Errorf("comment not capped: %d runes", n)
	}
}
