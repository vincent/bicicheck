package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"bicing-status/internal/api"
	"bicing-status/internal/janitor"
	"bicing-status/internal/push"
	"bicing-status/internal/ratelimit"
	"bicing-status/internal/store"
	"bicing-status/internal/token"
	"bicing-status/web"
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// healthcheck lets the distroless image probe itself (no curl available).
func healthcheck() int {
	addr := env("LISTEN_ADDR", ":8080")
	if addr[0] == ':' {
		addr = "127.0.0.1" + addr
	}
	c := http.Client{Timeout: 3 * time.Second}
	res, err := c.Get("http://" + addr + "/healthz")
	if err != nil || res.StatusCode != 200 {
		fmt.Fprintln(os.Stderr, "unhealthy:", err)
		return 1
	}
	return 0
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	secret := os.Getenv("HMAC_SECRET")
	if len(secret) < 32 {
		log.Fatal("HMAC_SECRET must be set to at least 32 characters")
	}
	st, err := store.Open(env("DB_PATH", "/data/app.db"))
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer st.Close()

	a := &api.API{Store: st, Signer: token.NewSigner([]byte(secret)), Now: time.Now, Static: web.Dist()}
	if v := os.Getenv("REPORT_DELAY"); v != "" { // e.g. REPORT_DELAY=1m for manual testing
		d, err := time.ParseDuration(v)
		if err != nil || d < 0 {
			log.Fatalf("invalid REPORT_DELAY %q", v)
		}
		a.ReportDelay = &d
	}

	a.Limiter = ratelimit.New()
	a.ProxyHeader = os.Getenv("TRUST_PROXY_HEADER") // e.g. X-Forwarded-For, CF-Connecting-IP
	a.AdminPassword = os.Getenv("ADMIN_PASSWORD")
	if a.AdminPassword == "" {
		log.Print("ADMIN_PASSWORD not set: /admin is disabled")
	}
	for _, w := range strings.Split(os.Getenv("NAME_BLOCKLIST"), ",") {
		if w = strings.TrimSpace(w); w != "" {
			a.NameBlocklist = append(a.NameBlocklist, w)
		}
	}

	// Web push: keys come from VAPID_PUBLIC_KEY/VAPID_PRIVATE_KEY, else are
	// generated once and kept in the database.
	keys, err := push.LoadOrCreateKeys(st, os.Getenv("VAPID_PUBLIC_KEY"), os.Getenv("VAPID_PRIVATE_KEY"))
	if err != nil {
		log.Fatalf("vapid keys: %v", err)
	}
	a.VAPIDPublicKey = keys.Public
	subject := env("VAPID_SUBJECT", os.Getenv("PUBLIC_URL"))
	if subject == "" {
		log.Print("warning: set PUBLIC_URL (or VAPID_SUBJECT) so push services can identify this server; iOS may reject pushes without it")
		subject = "https://localhost"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	sched := &push.Scheduler{
		Store:  st,
		Sender: &push.WebPush{Keys: keys, Subject: subject, Client: push.NewSafeClient()},
		Now:    time.Now,
	}
	go sched.Run(ctx)
	go (&janitor.Janitor{Store: st, Limiter: a.Limiter, Now: time.Now, Retention: store.DefaultRetention}).Run(ctx)

	srv := &http.Server{
		Addr:              env("LISTEN_ADDR", ":8080"),
		Handler:           a.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	log.Printf("listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
