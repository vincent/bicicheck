package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The admin page is server-rendered (no JS) and only exists when ADMIN_PASSWORD is set.
//
// Basic auth credentials are attached by the browser automatically, which
// makes plain POST forms CSRF-prone. So every POST needs (1) a CSRF token that
// only an authenticated page view can know, and (2) a non-cross-site origin.

const adminUser = "admin"

func sameSecret(a, b string) bool {
	ha, hb := sha256.Sum256([]byte(a)), sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(ha[:], hb[:]) == 1
}

func (a *API) csrfToken() string { return a.Signer.Hash("admin-csrf") }

func (a *API) adminOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if a.AdminPassword == "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")

		user, pass, ok := r.BasicAuth()
		if !ok || !sameSecret(user, adminUser) || !sameSecret(pass, a.AdminPassword) {
			// Only failures count, so a wrong-password flood is throttled
			// but the real admin is never locked out by their own use.
			if !a.Limiter.Allow("adminfail", a.ip(r), ruleAdminFail) {
				writeErr(w, http.StatusTooManyRequests, "too many attempts")
				return
			}
			w.Header().Set("WWW-Authenticate", `Basic realm="bicing-status admin", charset="UTF-8"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodPost {
			if s := r.Header.Get("Sec-Fetch-Site"); s != "" && s != "same-origin" && s != "none" {
				http.Error(w, "cross-site request refused", http.StatusForbidden)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
			if r.ParseForm() != nil || !sameSecret(r.PostFormValue("csrf"), a.csrfToken()) {
				http.Error(w, "bad csrf token", http.StatusForbidden)
				return
			}
		}
		h(w, r)
	}
}

var adminTmpl = template.Must(template.New("admin").Funcs(template.FuncMap{
	"stars": func(n int) string { return strings.Repeat("★", n) + strings.Repeat("☆", 5-n) },
}).Parse(`<!doctype html>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>bicing-status admin</title>
<style>
 body{font:15px system-ui,sans-serif;max-width:60rem;margin:1rem auto;padding:0 1rem}
 table{border-collapse:collapse;width:100%} td,th{border-bottom:1px solid #8885;padding:.35rem;text-align:left;vertical-align:top}
 tr.hidden td{opacity:.5} .c{overflow-wrap:anywhere} form{display:inline} input{font:inherit}
 button{font:inherit;cursor:pointer}
</style>
<h1>bicing-status admin</h1>
<p>{{.Totals.Bikes}} bikes · {{.Totals.Reports}} reports ({{.Totals.Hidden}} hidden)</p>

<h2>Dropped reports, last 7 days</h2>
{{if .Drops}}<table>{{range .Drops}}<tr><td>{{.Reason}}</td><td>{{.Count}}</td></tr>{{end}}</table>{{else}}<p>None.</p>{{end}}

<h2>Rename a bike</h2>
<form method="post" action="/admin/bikes/rename">
 <input type="hidden" name="csrf" value="{{.CSRF}}">
 <input name="bike" placeholder="bike number" required maxlength="32">
 <input name="name" placeholder="new name (empty clears)" maxlength="60">
 <button>Save</button>
</form>

<h2>Latest reports</h2>
<table>
<tr><th>When (UTC)</th><th>Bike</th><th>Score</th><th>Comment</th><th></th></tr>
{{range .Reports}}
<tr class="{{if .Hidden}}hidden{{end}}">
 <td>{{.CreatedAt.Format "2006-01-02 15:04"}}</td>
 <td>#{{.BikeID}}{{if .BikeName}}<br>{{.BikeName}}{{end}}</td>
 <td>{{stars .Score}}</td>
 <td class="c">{{.Comment}}</td>
 <td><form method="post" action="/admin/reports/{{.ID}}/hidden">
  <input type="hidden" name="csrf" value="{{$.CSRF}}">
  <input type="hidden" name="hidden" value="{{if .Hidden}}0{{else}}1{{end}}">
  <button>{{if .Hidden}}Unhide{{else}}Hide{{end}}</button></form></td>
</tr>
{{end}}
</table>
`))

func (a *API) adminIndex(w http.ResponseWriter, r *http.Request) {
	now := a.Now()
	reports, err1 := a.Store.RecentReports(100)
	drops, err2 := a.Store.DropStats(now, 7)
	totals, err3 := a.Store.Totals()
	if err1 != nil || err2 != nil || err3 != nil {
		log.Printf("admin: %v %v %v", err1, err2, err3)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	adminTmpl.Execute(w, map[string]any{"Reports": reports, "Drops": drops, "Totals": totals, "CSRF": a.csrfToken()})
}

func (a *API) adminHide(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if err := a.Store.SetReportHidden(id, r.PostFormValue("hidden") == "1"); err != nil {
		log.Printf("admin hide: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (a *API) adminRename(w http.ResponseWriter, r *http.Request) {
	bike := strings.TrimSpace(r.PostFormValue("bike"))
	name := strings.Join(strings.Fields(r.PostFormValue("name")), " ")
	if !bikeIDRe.MatchString(bike) || utf8.RuneCountInString(name) > 60 {
		http.Error(w, "bad bike or name", http.StatusBadRequest)
		return
	}
	if ok, err := a.Store.BikeExists(bike); err != nil || !ok {
		http.Error(w, "unknown bike", http.StatusNotFound)
		return
	}
	if err := a.Store.SetBikeName(bike, name); err != nil {
		log.Printf("admin rename: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}
