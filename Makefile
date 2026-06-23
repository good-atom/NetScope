GO ?= go
NPM ?= npm
PORT ?= 8080

.PHONY: dev api frontend lan build test clean

dev:
	@echo "Run 'make api' and 'make frontend' in separate terminals"

api:
	NETSCOPE_WEB_DIR=./frontend/dist $(GO) run ./cmd/netscope

frontend:
	cd frontend && $(NPM) run dev

lan:
	NETSCOPE_WEB_DIR=./frontend/dist NETSCOPE_ADDR=0.0.0.0:$(PORT) $(GO) run ./cmd/netscope

build:
	cd frontend && $(NPM) run build
	$(GO) build -o bin/netscope ./cmd/netscope

test:
	$(GO) test ./...
	cd frontend && $(NPM) run typecheck

clean:
	rm -rf bin frontend/dist
