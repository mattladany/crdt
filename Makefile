GO       ?= go
PKGS     ?= ./...
COVERAGE ?= coverage.txt

.DEFAULT_GOAL := help

.PHONY: help all fmt fmt-check vet tidy tidy-check build test race cover ci clean

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  %-12s %s\n", $$1, $$2}'

all: fmt vet tidy build test ## Format, vet, tidy, build and test

fmt: ## Format all Go files in place
	gofmt -s -w .

fmt-check: ## Fail if any Go file is not formatted
	@out="$$(gofmt -s -l .)"; \
	if [ -n "$$out" ]; then echo "Unformatted files:"; echo "$$out"; exit 1; fi

vet: ## Run go vet
	$(GO) vet $(PKGS)

tidy: ## Tidy go.mod and go.sum
	$(GO) mod tidy

tidy-check: ## Fail if go.mod or go.sum is not tidy
	$(GO) mod tidy -diff

build: ## Build all packages
	$(GO) build -v $(PKGS)

test: ## Run tests in shuffled order
	$(GO) test -count=1 -shuffle=on $(PKGS)

race: ## Run tests with the race detector (needs cgo and a C compiler)
	CGO_ENABLED=1 $(GO) test -count=1 -race -shuffle=on $(PKGS)

cover: ## Run tests with coverage and print a summary
	$(GO) test -count=1 -shuffle=on -coverprofile=$(COVERAGE) $(PKGS)
	$(GO) tool cover -func=$(COVERAGE)

ci: fmt-check vet tidy-check build ## Run the checks CI runs
	CGO_ENABLED=1 $(GO) test -v -count=1 -race -shuffle=on -coverprofile=$(COVERAGE) $(PKGS)

clean: ## Remove build and coverage artifacts
	$(GO) clean -testcache
	rm -f $(COVERAGE)
