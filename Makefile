.DEFAULT_GOAL := help

BINARY_DIR    := bin
BINARY_PATH   := $(BINARY_DIR)/api
PORT          ?= 8080
INSTANCE_ID   ?= api-1
PORT_2        ?= 8081
INSTANCE_ID_2 ?= api-2

ifeq ($(OS),Windows_NT)
  BINARY_PATH := $(BINARY_PATH).exe
endif

.PHONY: help \
	run run-2 build test test-coverage vet fmt tidy clean check env \
	health health-live health-ready api-list

help: ## Show available Makefile targets
	@echo "Available targets:"
	@echo ""
	@echo "  Application (Go / Gin):"
	@echo "    make env            - Copy .env.example to .env if missing"
	@echo "    make run            - Run the API server (cmd/api) on PORT=$(PORT)"
	@echo "    make run-2          - Start instance 2 on PORT=$(PORT_2) (POSIX shell)"
	@echo "    make build          - Build $(BINARY_PATH)"
	@echo "    make test           - Run uncached unit tests"
	@echo "    make test-coverage  - Run tests and print coverage summary"
	@echo "    make vet            - Run go vet ./..."
	@echo "    make fmt            - Format Go files with gofmt"
	@echo "    make tidy           - Run go mod tidy"
	@echo "    make check          - Run fmt, vet, test, and build"
	@echo "    make clean          - Remove bin/ and coverage.out"
	@echo ""
	@echo "  Smoke Checks (requires running server on PORT=$(PORT)):"
	@echo "    make health         - Check GET /health"
	@echo "    make health-live    - Check GET /health/live"
	@echo "    make health-ready   - Check GET /health/ready"
	@echo "    make api-list       - List items via GET /api/v1/items"

env:
	@if [ ! -f ".env" ]; then cp ".env.example" ".env" && echo "Created .env from .env.example"; else echo ".env already exists"; fi

run:
	go run ./cmd/api

run-2:
	SERVER_PORT=$(PORT_2) INSTANCE_ID=$(INSTANCE_ID_2) go run ./cmd/api

build:
	go build -o bin/api$(if $(filter Windows_NT,$(OS)),.exe,) ./cmd/api

test:
	go test -count=1 -v ./...

test-coverage:
	go test -count=1 -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

vet:
	go vet ./...

fmt:
	gofmt -w cmd internal migrations

tidy:
	go mod tidy

check: fmt vet test build

clean:
	rm -rf $(BINARY_DIR) coverage.out

health:
	curl -sS -i http://localhost:$(PORT)/health

health-live:
	curl -sS -i http://localhost:$(PORT)/health/live

health-ready:
	curl -sS -i http://localhost:$(PORT)/health/ready

api-list:
	curl -sS http://localhost:$(PORT)/api/v1/items
