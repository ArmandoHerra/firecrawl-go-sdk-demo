.DEFAULT_GOAL := help
.PHONY: help setup demo-all demo-scrape demo-crawl demo-map demo-search \
        demo-batch demo-extract demo-errors demo-pagination demo-client \
        build clean check-env

# ── Help ───────────────────────────────────────────
help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ── Setup ──────────────────────────────────────────
setup: ## Install dependencies
	go mod download
	go mod tidy

check-env: ## Verify FIRECRAWL_API_KEY is set
	@if [ -z "$$FIRECRAWL_API_KEY" ]; then \
		echo "Error: FIRECRAWL_API_KEY is not set"; \
		echo "Run: export FIRECRAWL_API_KEY=fc-your-api-key"; \
		exit 1; \
	fi

# ── Build ──────────────────────────────────────────
build: ## Build all demo binaries
	go build ./...

# ── Individual Demos ───────────────────────────────
demo-client: check-env ## Run client configuration demo
	go run ./cmd/demo-client

demo-scrape: check-env ## Run scrape URL demo
	go run ./cmd/demo-scrape

demo-crawl: check-env ## Run crawl URL demo
	go run ./cmd/demo-crawl

demo-map: check-env ## Run map URL demo
	go run ./cmd/demo-map

demo-search: check-env ## Run search demo
	go run ./cmd/demo-search

demo-batch: check-env ## Run batch scrape demo
	go run ./cmd/demo-batch

demo-extract: check-env ## Run extract demo
	go run ./cmd/demo-extract

demo-errors: check-env ## Run error handling demo
	go run ./cmd/demo-errors

demo-pagination: check-env ## Run pagination demo
	go run ./cmd/demo-pagination

# ── Run All ────────────────────────────────────────
demo-all: check-env ## Run all demos sequentially
	go run ./cmd/demo-all

# ── Cleanup ────────────────────────────────────────
clean: ## Remove build artifacts
	go clean ./...
