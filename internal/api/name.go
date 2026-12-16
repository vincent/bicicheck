package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"bicing-status/internal/store"
)

const (
	minNameRunes = 2
	maxNameRunes = 30
)

// A deliberately small starter list (en/es/ca). Add more with NAME_BLOCKLIST.
// This is a speed bump, not moderation: the admin page is the real backstop.
var builtinBlocklist = []string{
	"fuck", "shit", "cunt", "bitch", "nazi", "hitler", "rape",
	"puta", "puto", "mierda", "cabron", "cabrón", "coño", "polla", "gilipollas",
	"merda", "fill de puta", "collons",
}

var leet = strings.NewReplacer("0", "o", "1", "i", "3", "e", "4", "a", "5", "s", "7", "t", "@", "a", "$", "s", "!", "i")

// fold lowercases, undoes common substitutions and strips separators, so
// "F.u-c k" and "fvck"-style variants of a listed word still match.
func fold(s string) string {
	s = leet.Replace(strings.ToLower(s))
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

var errBadName = errors.New("invalid name")

// cleanName normalises and validates a user-supplied bike name.
func cleanName(s string, extraBlocked []string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if n := utf8.RuneCountInString(s); n < minNameRunes || n > maxNameRunes {
		return "", errBadName
	}
	letters := 0
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			letters++
		case r == ' ' || r == '-' || r == '\'' || r == '.' || r == '_':
		default:
			return "", errBadName
		}
	}
	if letters < 2 {
		return "", errBadName
	}
	folded := fold(s)
	for _, w := range append(append([]string{}, builtinBlocklist...), extraBlocked...) {
		if fw := fold(w); fw != "" && strings.Contains(folded, fw) {
			return "", errBadName
		}
	}
	return s, nil
}

type nameReq struct {
	Name      string `json:"name"`
	ScanToken string `json:"scan_token"`
	DeviceID  string `json:"device_id"`
}

// nameBike lets someone who has just scanned a bike name it, once. Later
// changes are admin-only.
func (a *API) nameBike(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	var req nameReq
	if !bikeIDRe.MatchString(id) || json.NewDecoder(r.Body).Decode(&req) != nil ||
		!deviceIDRe.MatchString(req.DeviceID) || len(req.ScanToken) > 200 {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	hash := a.Signer.Hash(req.ScanToken)
	tok, err := a.Store.LookupToken(hash)
	deviceHash := a.Signer.Hash(req.DeviceID)
	if err != nil || tok.BikeID != id || deviceHash != tok.DeviceHash || a.Signer.Verify(req.ScanToken, id, deviceHash) != nil {
		writeErr(w, http.StatusForbidden, "invalid scan token")
		return
	}
	if a.Now().Sub(tok.CreatedAt) > a.timing().MaxAge {
		writeErr(w, http.StatusGone, "scan token no longer usable")
		return
	}
	name, err := cleanName(req.Name, a.NameBlocklist)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid name")
		return
	}
	switch err := a.Store.NameBike(id, name); {
	case errors.Is(err, store.ErrNameTaken):
		writeErr(w, http.StatusConflict, "bike already named")
	case err != nil:
		log.Printf("name: %v", err)
		writeErr(w, http.StatusInternalServerError, "internal error")
	default:
		writeJSON(w, http.StatusOK, map[string]string{"name": name})
	}
}
