package main

import (
	"context"
	"errors"
	"os"
	"time"

	firecrawl "github.com/firewcrawl/firecrawl-go/v2"
	"github.com/ArmandoHerra/firecrawl-go-sdk-demo/internal/output"
)

func main() {
	output.Header("Search")
	apiKey := output.RequireAPIKey()

	app, err := firecrawl.NewFirecrawlApp(apiKey, "")
	if err != nil {
		output.Error("Failed to create client: %v", err)
		os.Exit(1)
	}

	demo1BasicSearch(app)
	time.Sleep(1 * time.Second)
	demo2CountryFilter(app)
	time.Sleep(1 * time.Second)
	demo3WithScrapeOptions(app)
	time.Sleep(1 * time.Second)
	demo4MultiSource(app)
}

// demo1BasicSearch demonstrates a basic web search with a result limit.
// Displays numbered results with title, URL, and truncated description.
func demo1BasicSearch(app *firecrawl.FirecrawlApp) {
	output.SubHeader("1. Basic Search")

	query := "Go programming language generics"
	output.Info("Searching: %q (limit: 5)", query)

	params := &firecrawl.SearchParams{
		Limit: output.Ptr(5),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	start := time.Now()
	result, err := app.Search(ctx, query, params)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Search failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("Search completed in %s", output.Duration(elapsed))

	if result.Warning != nil {
		output.Warn("API warning: %s", *result.Warning)
	}

	output.Info("Web results: %d", len(result.Data.Web))
	for i, r := range result.Data.Web {
		output.Info("%d. %s — %s", i+1, r.Title, r.URL)
		output.Info("   %s", output.Truncate(r.Description, 100))
	}

	output.Info("Credits used: %d", result.CreditsUsed)
}

// demo2CountryFilter demonstrates geo-targeted search using Country and
// Location parameters. Useful for location-aware result ranking.
func demo2CountryFilter(app *firecrawl.FirecrawlApp) {
	output.SubHeader("2. Country Filter (US / San Francisco)")

	query := "best restaurants"
	output.Info("Searching: %q (country: US, location: San Francisco)", query)

	params := &firecrawl.SearchParams{
		Limit:    output.Ptr(5),
		Country:  output.Ptr("US"),
		Location: output.Ptr("San Francisco"),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	start := time.Now()
	result, err := app.Search(ctx, query, params)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Search failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("Search completed in %s", output.Duration(elapsed))

	if result.Warning != nil {
		output.Warn("API warning: %s", *result.Warning)
	}

	output.Info("Location-filtered web results: %d", len(result.Data.Web))
	for i, r := range result.Data.Web {
		output.Info("%d. %s — %s", i+1, r.Title, r.URL)
		output.Info("   %s", output.Truncate(r.Description, 100))
	}

	output.Info("Credits used: %d", result.CreditsUsed)
}

// demo3WithScrapeOptions demonstrates combining search with inline scrape
// options to retrieve markdown content for each result. Shows a truncated
// content preview when markdown is available.
func demo3WithScrapeOptions(app *firecrawl.FirecrawlApp) {
	output.SubHeader("3. Search With Scrape Options (markdown content)")

	query := "golang context best practices"
	output.Info("Searching: %q (limit: 3, scrapeOptions: markdown)", query)

	params := &firecrawl.SearchParams{
		Limit: output.Ptr(3),
		ScrapeOptions: &firecrawl.ScrapeParams{
			Formats:         []string{"markdown"},
			OnlyMainContent: output.Ptr(true),
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	start := time.Now()
	result, err := app.Search(ctx, query, params)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Search failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("Search completed in %s", output.Duration(elapsed))

	if result.Warning != nil {
		output.Warn("API warning: %s", *result.Warning)
	}

	output.Info("Web results with content: %d", len(result.Data.Web))
	for i, r := range result.Data.Web {
		output.Info("%d. %s — %s", i+1, r.Title, r.URL)
		output.Info("   %s", output.Truncate(r.Description, 100))
		if r.Markdown != nil {
			output.Info("   Markdown preview (200 chars):")
			output.ContentPreview(output.Truncate(*r.Markdown, 200), 200)
		}
	}

	output.Info("Credits used: %d", result.CreditsUsed)
}

// demo4MultiSource demonstrates multi-source search combining web and news
// results in a single request. Web and news sections are displayed separately.
func demo4MultiSource(app *firecrawl.FirecrawlApp) {
	output.SubHeader("4. Multi-Source Search (web + news)")

	query := "artificial intelligence 2026"
	output.Info("Searching: %q (sources: web, news; limit: 5)", query)

	params := &firecrawl.SearchParams{
		Limit:   output.Ptr(5),
		Sources: []string{"web", "news"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	start := time.Now()
	result, err := app.Search(ctx, query, params)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Search failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("Search completed in %s", output.Duration(elapsed))

	if result.Warning != nil {
		output.Warn("API warning: %s", *result.Warning)
	}

	output.Info("Web results: %d", len(result.Data.Web))
	for i, r := range result.Data.Web {
		output.Info("%d. %s — %s", i+1, r.Title, r.URL)
		output.Info("   %s", output.Truncate(r.Description, 100))
	}

	output.Separator()

	if len(result.Data.News) == 0 {
		output.Info("No news results available")
	} else {
		output.Info("News results: %d", len(result.Data.News))
		for i, n := range result.Data.News {
			output.Info("%d. %s — %s", i+1, n.Title, n.Date)
			output.Info("   %s", output.Truncate(n.Snippet, 100))
		}
	}

	output.Info("Credits used: %d", result.CreditsUsed)
}
