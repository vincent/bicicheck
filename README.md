# bicing-status

Check a Bicing bike's condition before renting it. No accounts. Scan the bike's QR code
(or type its number) to see its recent status; tap *I unlocked it* and about 10 minutes later you get a reminder
to rate it (just looking? no tap, no reminder). Go + SQLite + Svelte, one Docker image.

## Run

```sh
cp docker-compose.example.yml docker-compose.yml   # set HMAC_SECRET and PUBLIC_URL
docker compose up -d
```

Serve it over **HTTPS** (Caddy, Traefik, a Cloudflare tunnel…): browsers only allow the
camera and push notifications on secure origins. On iPhone, notifications only work once the
app is added to the Home Screen.

## Configuration

| Variable | Default | Purpose |
|---|---|---|
| `HMAC_SECRET` | — (required, ≥32 chars) | Signs scan tokens and hashes device ids |
| `PUBLIC_URL` | — | Sender identity for push services |
| `ADMIN_PASSWORD` | unset (admin off) | Enables `/admin` (user `admin`) |
| `TRUST_PROXY_HEADER` | unset | Header holding the real client IP behind a proxy |
| `NAME_BLOCKLIST` | — | Extra forbidden bike-name words |
| `VAPID_PUBLIC_KEY` / `VAPID_PRIVATE_KEY` | generated, stored in DB | Web push keys |
| `REPORT_DELAY` | `10m` | Wait before a report is accepted (use `1m` to test) |
| `DB_PATH` / `LISTEN_ADDR` | `/data/app.db` / `:8080` | |

## Privacy

- Reports are anonymous: no token, device or IP is stored with them.
- Hashed device ids and scan tokens are deleted after 48 h; reports after 90 days.
- Rate limiting is in memory only (salted hash of the IP, gone on restart).
- The server always answers "ok" to a report, whether or not it kept it. Dropped reports are
  only counted by reason in `/admin`.

## Develop

```sh
cd web && npm ci && npm run build   # the Go binary embeds web/dist
go test ./...  &&  (cd web && npm test)
HMAC_SECRET=$(openssl rand -hex 32) DB_PATH=./dev.db go run ./cmd/server
```
Or run both in watch mode with `make dev` (air for Go, vite for the frontend, which proxies `/api` to :8080). Override defaults like `make dev DB_PATH=./x.db`.
