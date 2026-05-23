APP := go-app-boilerplate
MAIN := ./cmd/$(APP)

# Load .env into the environment for `make run`, if present.
ifneq (,$(wildcard .env))
include .env
export
endif

.PHONY: run build test vet fmt tidy clean

run: ## Run the server (loads .env if present)
	go run $(MAIN)

build: ## Build the binary into ./bin
	go build -o bin/$(APP) $(MAIN)

test: ## Run all tests
	go test ./...

vet: ## Run go vet
	go vet ./...

fmt: ## Format all Go files
	go fmt ./...

tidy: ## Tidy go.mod/go.sum
	go mod tidy

clean: ## Remove build artifacts
	rm -rf bin
