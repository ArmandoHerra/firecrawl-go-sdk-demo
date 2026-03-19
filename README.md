# Firecrawl Go SDK Demo

A demo application showcasing web scraping and crawling capabilities using the Firecrawl Go SDK v2. Each demo is a self-contained module under `cmd/` that can be run independently, serving as both a showcase and practical reference implementation for SDK consumers.

## Getting Started

### Prerequisites

- Go 1.22+
- A [Firecrawl](https://firecrawl.dev) API key

### Setup

```bash
git clone https://github.com/ArmandoHerra/firecrawl-go-sdk-demo.git
cd firecrawl-go-sdk-demo
cp .env.example .env  # Add your FIRECRAWL_API_KEY
go mod download
```

## Development

Run individual demos:

```bash
go run ./cmd/<demo-name>
```

Or use Makefile targets:

```bash
make demo-scrape
make demo-crawl
```

## License

TBD
