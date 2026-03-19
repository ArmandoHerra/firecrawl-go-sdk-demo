# Firecrawl Go SDK v2 Demo

A collection of self-contained demo programs showcasing web scraping, crawling, mapping, search, and structured extraction using the [Firecrawl Go SDK v2](https://github.com/ArmandoHerra/firecrawl-go). Each demo under `cmd/` is an independent, runnable example that serves as practical reference material for SDK consumers.

---

## Prerequisites

- **Go 1.23+**
- **Firecrawl API key** — get one at [firecrawl.dev](https://firecrawl.dev)

---

## Quick Start

```bash
# 1. Clone the repository
git clone https://github.com/ArmandoHerra/firecrawl-go-sdk-demo.git

# 2. Enter the project directory
cd firecrawl-go-sdk-demo

# 3. Export your API key
export FIRECRAWL_API_KEY=fc-your-api-key-here

# 4. Run your first demo
make demo-scrape
```

---

## Available Demos

| Demo | Description | Credits (~) |
|------|-------------|-------------|
| `demo-client` | Client construction, configuration options, and credential inspection | ~1 |
| `demo-scrape` | 6 ScrapeURL demonstrations: basic, multi-format, tag filtering, JSON extraction, advanced options, PDF | ~6 |
| `demo-map` | 4 MapURL demonstrations: basic site map, filtered discovery, async map, limit control | ~4 |
| `demo-search` | 4 Search demonstrations: basic query, format selection, LLM extraction, result pagination | ~7 |
| `demo-crawl` | 4 Crawl demonstrations: synchronous, async with polling, job cancellation, status inspection | ~12 |
| `demo-batch` | 4 Batch scrape demonstrations: synchronous batch, async batch, status polling, mixed formats | ~10 |
| `demo-extract` | 4 Extract demonstrations: synchronous extraction, async extraction, schema prompting, status polling | ~8 |
| `demo-errors` | 6 Error handling demonstrations: API errors, network timeouts, invalid keys, context cancellation | ~3 |
| `demo-pagination` | 4 Pagination demonstrations: crawl pagination, batch pagination, cursor traversal, page limits | ~25 |
| **`demo-all`** | Runs all demos sequentially | **~76** |

> **Note:** Credit costs are approximate and vary with page size and LLM extraction usage.

---

## Running Individual Demos

Use the Makefile targets (recommended — validates `FIRECRAWL_API_KEY` is set first):

```bash
make demo-scrape
make demo-crawl
make demo-map
make demo-search
make demo-batch
make demo-extract
make demo-errors
make demo-pagination
make demo-client
```

Or run directly with `go run`:

```bash
go run ./cmd/demo-scrape
go run ./cmd/demo-crawl
go run ./cmd/demo-map
```

---

## Running All Demos

```bash
make demo-all
```

> **Warning:** Running all demos sequentially consumes approximately **76 Firecrawl credits**. Pagination demos alone use ~25 credits due to multi-page crawl traversal. Ensure your account has sufficient credits before proceeding.

---

## API Endpoints Covered

| Demo | SDK Methods | API Endpoints |
|------|-------------|---------------|
| `demo-client` | `NewFirecrawlApp`, `Version`, `String` | — |
| `demo-scrape` | `ScrapeURL` | `POST /v1/scrape` |
| `demo-map` | `MapURL` | `POST /v1/map` |
| `demo-search` | `Search` | `POST /v1/search` |
| `demo-crawl` | `CrawlURL`, `AsyncCrawlURL`, `CheckCrawlStatus`, `CancelCrawlJob` | `POST /v1/crawl`, `GET /v1/crawl/{id}`, `DELETE /v1/crawl/{id}` |
| `demo-batch` | `BatchScrapeURLs`, `AsyncBatchScrapeURLs`, `CheckBatchScrapeStatus` | `POST /v1/batch/scrape`, `GET /v1/batch/scrape/{id}` |
| `demo-extract` | `Extract`, `AsyncExtract`, `CheckExtractStatus` | `POST /v1/extract`, `GET /v1/extract/{id}` |
| `demo-errors` | `ScrapeURL` (error paths) | `POST /v1/scrape` |
| `demo-pagination` | `AsyncCrawlURL`, `CheckCrawlStatus`, `GetCrawlStatusPage`, `AsyncBatchScrapeURLs`, `CheckBatchScrapeStatus` | `GET /v1/crawl/{id}`, `GET /v1/crawl/{id}?cursor=...` |

---

## Expected Output

Example output from `make demo-scrape`:

```
══════════════════════════════════════════════════════════
  Scrape URL
══════════════════════════════════════════════════════════

── 1. Basic Scrape ──────────────────────────────────────
[INFO]  Scraping: https://www.scrapethissite.com
[OK]    Scrape completed in 2.341s
[INFO]  Markdown preview (500 chars):
        # Sandbox Pages for Web Scraping Practice
        Welcome to Scrape This Site, a free sandbox ...
[INFO]  Title: Scrape This Site | Free Web Scraping Sandbox
[INFO]  SourceURL: https://www.scrapethissite.com
[INFO]  StatusCode: 200

── 2. Multiple Formats ──────────────────────────────────
[INFO]  Scraping: https://news.ycombinator.com (formats: markdown, html, links)
[OK]    Scrape completed in 1.892s
[INFO]  Markdown length: 4201 chars
[INFO]  HTML length: 9835 chars
[INFO]  Links found: 142
[INFO]  First 5 links:
        [1] https://news.ycombinator.com
        ...
```

---

## Configuration

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `FIRECRAWL_API_KEY` | **Yes** | — | Your Firecrawl API key (`fc-...`) |
| `FIRECRAWL_API_URL` | No | `https://api.firecrawl.dev` | Override to point at a self-hosted instance |

Set variables before running any demo:

```bash
export FIRECRAWL_API_KEY=fc-your-key-here
export FIRECRAWL_API_URL=https://your-self-hosted-instance.example.com  # optional
```

---

## Coming Soon

**Phase 6 demos** are planned for a future release:

| Demo | Description |
|------|-------------|
| `demo-browser` | Direct browser automation: clicking, form submission, screenshot capture using Firecrawl's browser actions API |
| `demo-watcher` | Real-time site monitoring with webhook configuration and change detection across scheduled crawl runs |
| `demo-agent` | Agentic web research: multi-step autonomous browsing using the Firecrawl agent API for goal-directed information gathering |

---

## Troubleshooting

**`Error: FIRECRAWL_API_KEY is not set`**
Run `export FIRECRAWL_API_KEY=fc-your-key` before executing any make target.

**`HTTP 429` / rate limit errors**
You have exceeded your plan's rate limit. Wait a moment and retry, or reduce concurrent requests.

**`context deadline exceeded`**
The page took too long to load. Try increasing the `Timeout` parameter in `ScrapeParams` (value in milliseconds).

**`cannot find module providing package`**
Run `go mod download` from the project root to fetch all dependencies.

**SDK version mismatch / `replace` directive errors**
This repo uses a `replace` directive in `go.mod` pointing to the local fork at `../firecrawl-go`. Ensure the fork is cloned at the same directory level as this repo, or update the directive to point at the correct path.

**`context deadline exceeded` during crawl**
Long crawls can exceed the Go context timeout. Increase the `context.WithTimeout` duration in the relevant demo file, or switch to the async pattern (`AsyncCrawlURL` + `CheckCrawlStatus`) which polls independently of a single context.

---

## SDK Reference

- **Fork used in this demo:** [github.com/ArmandoHerra/firecrawl-go](https://github.com/ArmandoHerra/firecrawl-go)
- **Upstream SDK:** [github.com/mendableai/firecrawl-go](https://github.com/mendableai/firecrawl-go)
- **Firecrawl API docs:** [docs.firecrawl.dev](https://docs.firecrawl.dev)
