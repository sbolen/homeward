SHELL := /bin/bash
VERSION ?= 0.1.0
BIN_DIR := bin
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: all build web web-deps fake test test-go test-web dev dev-ui demo fmt clean

all: build

# Production binary with the frontend embedded.
build: web
	@mkdir -p $(BIN_DIR)
	go build -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/homeward ./cmd/homeward

# Frontend dependencies, installed only when package files change.
web-deps: web/node_modules/.install-stamp

web/node_modules/.install-stamp: web/package.json web/package-lock.json
	cd web && npm ci --no-audit --no-fund
	@touch $@

web: web-deps
	cd web && npm run build

# Development-only synthetic Amazon API.
fake:
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/fakeamazon ./cmd/fakeamazon

# Run the real server in demo mode against the synthetic Amazon API.
demo: build fake
	@echo "Homeward demo → http://127.0.0.1:8787"
	@echo "Paste these demo cookies on the connect screen:"
	@echo "  session-id=demo; ubid-main=demo; at-main=demo"
	@trap 'kill $$FAKE_PID $$APP_PID 2>/dev/null; wait $$FAKE_PID $$APP_PID 2>/dev/null' EXIT INT TERM; \
	./$(BIN_DIR)/fakeamazon -addr 127.0.0.1:8788 -count 164 -chunk-delay 25ms & FAKE_PID=$$!; \
	HOMEWARD_AMAZON_API_BASE=http://127.0.0.1:8788 \
	HOMEWARD_DOWNLOAD_BASE=http://127.0.0.1:8788 \
	HOMEWARD_REQUEST_DELAY=0 \
	HOMEWARD_DATA_DIR=./.demo/data \
	HOMEWARD_PHOTOS_DIR=./.demo/photos \
	./$(BIN_DIR)/homeward -addr 127.0.0.1:8787 & APP_PID=$$!; \
	wait

# Run the Go server (expects frontend already built with `make web`).
dev:
	go run ./cmd/homeward

# Vite dev server with hot reload, proxying /api to 127.0.0.1:8787.
dev-ui: web-deps
	cd web && npm run dev

test: test-go test-web

test-go:
	go test ./...

test-web: web-deps
	cd web && npm run typecheck

fmt:
	gofmt -w cmd internal web/embed.go

clean:
	rm -rf $(BIN_DIR) .demo web/dist/assets web/dist/index.html web/dist/favicon.svg
