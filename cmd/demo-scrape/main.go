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
	output.Header("Scrape URL")
	apiKey := output.RequireAPIKey()

	app, err := firecrawl.NewFirecrawlApp(apiKey, "")
	if err != nil {
		output.Error("Failed to create client: %v", err)
		os.Exit(1)
	}

	demo1BasicScrape(app)
	time.Sleep(1 * time.Second)
	demo2MultipleFormats(app)
	time.Sleep(1 * time.Second)
	demo3TagFiltering(app)
	time.Sleep(1 * time.Second)
	demo4JsonExtraction(app)
	time.Sleep(1 * time.Second)
	demo5AdvancedOptions(app)
	time.Sleep(1 * time.Second)
	demo6PdfScrape(app)
}

// demo1BasicScrape demonstrates a minimal scrape with no parameters —
// just a URL. Shows the returned markdown and key metadata fields.
func demo1BasicScrape(app *firecrawl.FirecrawlApp) {
	output.SubHeader("1. Basic Scrape")

	url := "https://www.scrapethissite.com"
	output.Info("Scraping: %s", url)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	start := time.Now()
	result, err := app.ScrapeURL(ctx, url, nil)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Scrape failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		output.Info("Skipping to next demonstration...")
		return
	}
	output.Success("Scrape completed in %s", output.Duration(elapsed))

	if result.Markdown == "" {
		output.Warn("No markdown content returned")
	} else {
		output.Info("Markdown preview (500 chars):")
		output.ContentPreview(result.Markdown, 500)
	}

	if result.Metadata == nil {
		output.Warn("No metadata returned")
		return
	}
	if result.Metadata.Title != nil {
		output.Info("Title: %s", *result.Metadata.Title)
	}
	if result.Metadata.SourceURL != nil {
		output.Info("SourceURL: %s", *result.Metadata.SourceURL)
	}
	if result.Metadata.StatusCode != nil {
		output.Info("StatusCode: %d", *result.Metadata.StatusCode)
	}
}

// demo2MultipleFormats requests markdown, HTML, and links simultaneously
// with OnlyMainContent enabled to strip boilerplate. Displays counts and
// a truncated HTML preview, plus the first 5 links.
func demo2MultipleFormats(app *firecrawl.FirecrawlApp) {
	output.SubHeader("2. Multiple Formats")

	url := "https://news.ycombinator.com"
	output.Info("Scraping: %s (formats: markdown, html, links)", url)

	params := &firecrawl.ScrapeParams{
		Formats:         []string{"markdown", "html", "links"},
		OnlyMainContent: output.Ptr(true),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	start := time.Now()
	result, err := app.ScrapeURL(ctx, url, params)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Scrape failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		output.Info("Skipping to next demonstration...")
		return
	}
	output.Success("Scrape completed in %s", output.Duration(elapsed))

	output.Info("Markdown length: %d chars", len(result.Markdown))
	output.Info("HTML length: %d chars", len(result.HTML))
	if result.HTML != "" {
		output.Info("HTML preview (200 chars):")
		output.ContentPreview(output.Truncate(result.HTML, 200), 200)
	}

	if len(result.Links) == 0 {
		output.Info("No links found")
	} else {
		output.Info("Links found: %d", len(result.Links))
		limit := 5
		if len(result.Links) < limit {
			limit = len(result.Links)
		}
		output.Info("First %d links:", limit)
		for i := 0; i < limit; i++ {
			output.Info("  [%d] %s", i+1, result.Links[i])
		}
	}
}

// demo3TagFiltering demonstrates include/exclude tag filtering to extract
// only heading elements and suppress navigation and footer noise.
func demo3TagFiltering(app *firecrawl.FirecrawlApp) {
	output.SubHeader("3. Tag Filtering (include h1/h2/h3, exclude nav/footer)")

	url := "https://www.scrapethissite.com"
	output.Info("Scraping: %s (headings only)", url)

	params := &firecrawl.ScrapeParams{
		IncludeTags: []string{"h1", "h2", "h3"},
		ExcludeTags: []string{"nav", "footer"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	start := time.Now()
	result, err := app.ScrapeURL(ctx, url, params)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Scrape failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		output.Info("Skipping to next demonstration...")
		return
	}
	output.Success("Scrape completed in %s", output.Duration(elapsed))

	if result.Markdown == "" {
		output.Warn("No markdown content returned")
		return
	}
	output.Info("Filtered markdown (headings only, 500 chars):")
	output.ContentPreview(result.Markdown, 500)
}

// demo4JsonExtraction uses LLM-powered structured extraction with an explicit
// JSON schema to pull the top 5 Hacker News stories as typed objects.
func demo4JsonExtraction(app *firecrawl.FirecrawlApp) {
	output.SubHeader("4. JSON Extraction (LLM schema)")

	url := "https://news.ycombinator.com"
	output.Info("Scraping: %s (extracting top stories as structured JSON)", url)

	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"top_stories": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"title":  map[string]any{"type": "string"},
						"url":    map[string]any{"type": "string"},
						"points": map[string]any{"type": "integer"},
					},
				},
			},
		},
	}

	params := &firecrawl.ScrapeParams{
		Formats: []string{"json"},
		JsonOptions: &firecrawl.JsonOptions{
			Schema: schema,
			Prompt: output.Ptr("Extract the top 5 stories"),
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	start := time.Now()
	result, err := app.ScrapeURL(ctx, url, params)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Scrape failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		output.Info("Skipping to next demonstration...")
		return
	}
	output.Success("Scrape completed in %s", output.Duration(elapsed))

	if len(result.JSON) == 0 {
		output.Warn("JSON extraction returned empty result")
		output.JSON("Extracted data:", map[string]any{})
		return
	}
	output.JSON("Extracted top stories:", result.JSON)
}

// demo5AdvancedOptions demonstrates mobile rendering, ad blocking, and
// geo-location targeting together on a single scrape call.
func demo5AdvancedOptions(app *firecrawl.FirecrawlApp) {
	output.SubHeader("5. Advanced Options (mobile, blockAds, location)")

	url := "https://www.scrapethissite.com"
	output.Info("Scraping: %s (mobile=true, blockAds=true, location=US/en)", url)

	params := &firecrawl.ScrapeParams{
		Mobile:   output.Ptr(true),
		BlockAds: output.Ptr(true),
		Timeout:  output.Ptr(30000),
		Location: &firecrawl.LocationConfig{
			Country:   "US",
			Languages: []string{"en"},
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	start := time.Now()
	result, err := app.ScrapeURL(ctx, url, params)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Scrape failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		output.Info("Skipping to next demonstration...")
		return
	}
	output.Success("Scrape completed in %s (mobile rendering, ads blocked)", output.Duration(elapsed))

	if result.Markdown == "" {
		output.Warn("No markdown content returned")
		return
	}
	output.Info("Content preview (mobile-rendered, 500 chars):")
	output.ContentPreview(result.Markdown, 500)
}

// demo6PdfScrape demonstrates that the scraper handles PDF URLs transparently —
// Firecrawl converts the PDF to markdown automatically.
func demo6PdfScrape(app *firecrawl.FirecrawlApp) {
	output.SubHeader("6. PDF Scrape")

	url := "https://arxiv.org/pdf/astro-ph/9301001"
	output.Info("Scraping PDF: %s", url)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	start := time.Now()
	result, err := app.ScrapeURL(ctx, url, nil)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Scrape failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		output.Info("Skipping to next demonstration...")
		return
	}
	output.Success("PDF scrape completed in %s", output.Duration(elapsed))

	if result.Markdown == "" {
		output.Warn("No markdown content extracted from PDF")
		return
	}
	output.Info("Extracted markdown from PDF (500 chars):")
	output.ContentPreview(result.Markdown, 500)
}
