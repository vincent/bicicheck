.PHONY: dev dev-backend dev-web test build

# Dev defaults; override with e.g. `make dev DB_PATH=./other.db`
HMAC_SECRET ?= dev-secret-dev-secret-dev-secret-0123456789
DB_PATH     ?= ./dev.db
LISTEN_ADDR ?= :8080
REPORT_DELAY ?= 1m

# Backend (air) + frontend (vite) in watch mode. Ctrl-C stops both.
dev: web/node_modules
	@trap 'kill 0' INT TERM EXIT; \
	$(MAKE) --no-print-directory dev-backend & \
	$(MAKE) --no-print-directory dev-web & \
	wait

dev-backend:
	HMAC_SECRET='$(HMAC_SECRET)' DB_PATH='$(DB_PATH)' LISTEN_ADDR='$(LISTEN_ADDR)' REPORT_DELAY='$(REPORT_DELAY)' \
	go run github.com/air-verse/air@latest \
		--build.cmd "go build -o ./tmp/server ./cmd/server" \
		--build.bin ./tmp/server \
		--build.include_ext go,sql \
		--build.exclude_dir web,tmp,data

dev-web: web/node_modules
	cd web && npm run dev

web/node_modules: web/package-lock.json
	cd web && npm ci
	@touch $@

test:
	go test ./...
	cd web && npm test

build: web/node_modules
	cd web && npm run build
	go build -o ./tmp/server ./cmd/server
