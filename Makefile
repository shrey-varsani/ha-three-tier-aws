.DEFAULT_GOAL := help

BACKEND_DIR   := backend
BINARY_DIR    := $(BACKEND_DIR)/bin
BINARY_PATH   := $(BINARY_DIR)/server
PORT          ?= 8080
INSTANCE_ID   ?= api-1
PORT_2        ?= 8081
INSTANCE_ID_2 ?= api-2

ifeq ($(OS),Windows_NT)
  BINARY_PATH := $(BINARY_PATH).exe
endif

.PHONY: help \
	run build test vet fmt tidy clean check \
	backend-env backend-run backend-run-2 backend-build backend-test backend-test-coverage backend-vet backend-fmt backend-tidy backend-clean \
	health health-live health-ready api-list

help: ## Show available Makefile targets
	@echo "Available targets:"
	@echo ""
	@echo "  Shortcuts:"
	@echo "    make run                  - Run the Go backend server (alias: backend-run)"
	@echo "    make build                - Compile backend binary (alias: backend-build)"
	@echo "    make test                 - Run backend unit tests (alias: backend-test)"
	@echo "    make vet                  - Run go vet on backend (alias: backend-vet)"
	@echo "    make fmt                  - Format Go source files (alias: backend-fmt)"
	@echo "    make tidy                 - Tidy Go module dependencies (alias: backend-tidy)"
	@echo "    make check                - Run fmt, vet, test, and build"
	@echo "    make clean                - Remove build and coverage artifacts (alias: backend-clean)"
	@echo ""
	@echo "  Backend (Go / Gin):"
	@echo "    make backend-env          - Copy backend/.env.example to backend/.env if missing"
	@echo "    make backend-run          - Start backend instance 1 on PORT=$(PORT)"
	@echo "    make backend-run-2        - Start backend instance 2 on PORT=$(PORT_2) (POSIX shell)"
	@echo "    make backend-build        - Build $(BINARY_PATH)"
	@echo "    make backend-test         - Run uncached unit tests"
	@echo "    make backend-test-coverage - Run tests and generate backend/coverage.out"
	@echo "    make backend-vet          - Run go vet ./..."
	@echo "    make backend-fmt          - Format Go files with gofmt"
	@echo "    make backend-tidy         - Run go mod tidy"
	@echo "    make backend-clean        - Delete compiled binaries and coverage.out"
	@echo ""
	@echo "  Smoke Checks (requires running backend on PORT=$(PORT)):"
	@echo "    make health               - Check GET /health"
	@echo "    make health-live          - Check GET /health/live"
	@echo "    make health-ready         - Check GET /health/ready"
	@echo "    make api-list             - List items via GET /api/v1/items"

# ------------------------------------------------------------------------------
# Aggregate shortcuts
# ------------------------------------------------------------------------------
run: backend-run
build: backend-build
test: backend-test
vet: backend-vet
fmt: backend-fmt
tidy: backend-tidy
clean: backend-clean

check: backend-fmt backend-vet backend-test backend-build

# ------------------------------------------------------------------------------
# Backend (Go / Gin + PostgreSQL)
# ------------------------------------------------------------------------------
backend-env:
	@if [ ! -f "$(BACKEND_DIR)/.env" ]; then cp "$(BACKEND_DIR)/.env.example" "$(BACKEND_DIR)/.env" && echo "Created $(BACKEND_DIR)/.env from .env.example"; else echo "$(BACKEND_DIR)/.env already exists"; fi

backend-run:
	go -C $(BACKEND_DIR) run ./cmd/server

backend-run-2:
	SERVER_PORT=$(PORT_2) INSTANCE_ID=$(INSTANCE_ID_2) go -C $(BACKEND_DIR) run ./cmd/server

backend-build:
	go -C $(BACKEND_DIR) build -o bin/server$(if $(filter Windows_NT,$(OS)),.exe,) ./cmd/server

backend-test:
	go -C $(BACKEND_DIR) test -count=1 -v ./...

backend-test-coverage:
	go -C $(BACKEND_DIR) test -count=1 -coverprofile=coverage.out ./...
	go -C $(BACKEND_DIR) tool cover -func=coverage.out

backend-vet:
	go -C $(BACKEND_DIR) vet ./...

backend-fmt:
	gofmt -w $(BACKEND_DIR)

backend-tidy:
	go -C $(BACKEND_DIR) mod tidy

backend-clean:
	rm -rf $(BINARY_DIR) $(BACKEND_DIR)/coverage.out

# ------------------------------------------------------------------------------
# Health & API smoke checks
# ------------------------------------------------------------------------------
health:
	curl -sS -i http://localhost:$(PORT)/health

health-live:
	curl -sS -i http://localhost:$(PORT)/health/live

health-ready:
	curl -sS -i http://localhost:$(PORT)/health/ready

api-list:
	curl -sS http://localhost:$(PORT)/api/v1/items
