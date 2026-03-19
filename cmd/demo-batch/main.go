package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	firecrawl "github.com/firewcrawl/firecrawl-go/v2"
	"github.com/ArmandoHerra/firecrawl-go-sdk-demo/internal/output"
)

func main() {
	output.Header("Batch Scrape")
	apiKey := output.RequireAPIKey()

	app, err := firecrawl.NewFirecrawlApp(apiKey, "")
	if err != nil {
		output.Error("Failed to create client: %v", err)
		os.Exit(1)
	}

	demo1SyncBatch(app)
	time.Sleep(1 * time.Second)
	demo2AsyncBatch(app)
	time.Sleep(1 * time.Second)
	demo3InvalidURLs(app)
	time.Sleep(1 * time.Second)
	demo4IdempotencyKey(app)
}

// demo1SyncBatch demonstrates a synchronous batch scrape using BatchScrapeURLs.
// Blocks until the batch job completes, then shows per-URL results (title,
// markdown length) and total credits used.
func demo1SyncBatch(app *firecrawl.FirecrawlApp) {
	output.SubHeader("1. Sync Batch Scrape")

	urls := []string{
		"https://www.scrapethissite.com",
		"https://news.ycombinator.com",
		"https://httpbin.org",
	}
	output.Info("Batch scraping %d URLs synchronously", len(urls))
	for i, u := range urls {
		output.Info("  [%d] %s", i+1, u)
	}

	params := &firecrawl.BatchScrapeParams{
		ScrapeOptions: firecrawl.ScrapeParams{
			Formats:         []string{"markdown"},
			OnlyMainContent: output.Ptr(true),
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	start := time.Now()
	result, err := app.BatchScrapeURLs(ctx, urls, params, nil)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Batch scrape failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("Batch scrape completed in %s", output.Duration(elapsed))

	output.Info("Status:       %s", result.Status)
	output.Info("Total:        %d", result.Total)
	output.Info("Completed:    %d", result.Completed)
	output.Info("Credits used: %d", result.CreditsUsed)

	if len(result.Data) == 0 {
		output.Warn("No pages returned")
		return
	}

	output.Info("Per-URL results:")
	for i, page := range result.Data {
		title := "(no title)"
		if page.Metadata != nil && page.Metadata.Title != nil {
			title = *page.Metadata.Title
		}
		output.Info("  [%d] Title: %s | Markdown length: %d chars", i+1, title, len(page.Markdown))
	}
}

// demo2AsyncBatch demonstrates an asynchronous batch scrape using AsyncBatchScrapeURLs.
// Starts the job, then polls CheckBatchScrapeStatus every 2 seconds until
// the job reaches "completed" or "failed", showing progress on each poll.
func demo2AsyncBatch(app *firecrawl.FirecrawlApp) {
	output.SubHeader("2. Async Batch Scrape with Status Polling")

	urls := []string{
		"https://www.scrapethissite.com",
		"https://news.ycombinator.com",
	}
	output.Info("Starting async batch scrape of %d URLs", len(urls))
	for i, u := range urls {
		output.Info("  [%d] %s", i+1, u)
	}

	params := &firecrawl.BatchScrapeParams{
		ScrapeOptions: firecrawl.ScrapeParams{
			Formats:         []string{"markdown"},
			OnlyMainContent: output.Ptr(true),
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	batchResp, err := app.AsyncBatchScrapeURLs(ctx, urls, params, nil)
	if err != nil {
		output.Error("AsyncBatchScrapeURLs failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}

	jobID := batchResp.ID
	output.Success("Batch scrape job started — ID: %s", jobID)

	for {
		if ctx.Err() != nil {
			output.Warn("Context cancelled while polling: %v", ctx.Err())
			return
		}

		time.Sleep(2 * time.Second)

		status, err := app.CheckBatchScrapeStatus(ctx, jobID)
		if err != nil {
			output.Error("CheckBatchScrapeStatus failed: %v", err)
			var apiErr *firecrawl.APIError
			if errors.As(err, &apiErr) {
				output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
			}
			return
		}

		output.Info("Status: %-12s  completed: %d / %d  credits: %d",
			status.Status, status.Completed, status.Total, status.CreditsUsed)

		if status.Status == "completed" || status.Status == "failed" {
			if status.Status == "failed" {
				output.Error("Batch scrape job failed")
				return
			}
			output.Success("Batch scrape job completed")
			output.Info("Total pages: %d  Credits used: %d", status.Total, status.CreditsUsed)
			output.Info("Pages in result set: %d", len(status.Data))
			for i, page := range status.Data {
				title := "(no title)"
				if page.Metadata != nil && page.Metadata.Title != nil {
					title = *page.Metadata.Title
				}
				output.Info("  [%d] %s | Markdown length: %d chars", i+1, title, len(page.Markdown))
			}
			return
		}
	}
}

// demo3InvalidURLs demonstrates BatchScrapeURLs with IgnoreInvalidURLs enabled.
// Includes one non-existent domain to show which URLs succeed vs fail, and
// displays the results for valid URLs.
func demo3InvalidURLs(app *firecrawl.FirecrawlApp) {
	output.SubHeader("3. Batch Scrape with Invalid URL Handling")

	urls := []string{
		"https://www.scrapethissite.com",
		"https://this-domain-does-not-exist-xyz.com",
		"https://news.ycombinator.com",
	}
	output.Info("Batch scraping %d URLs (one invalid) with IgnoreInvalidURLs=true", len(urls))
	for i, u := range urls {
		output.Info("  [%d] %s", i+1, u)
	}

	params := &firecrawl.BatchScrapeParams{
		ScrapeOptions: firecrawl.ScrapeParams{
			Formats:         []string{"markdown"},
			OnlyMainContent: output.Ptr(true),
		},
		IgnoreInvalidURLs: output.Ptr(true),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	start := time.Now()
	result, err := app.BatchScrapeURLs(ctx, urls, params, nil)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Batch scrape failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("Batch scrape completed in %s", output.Duration(elapsed))

	output.Info("Status:       %s", result.Status)
	output.Info("Total:        %d", result.Total)
	output.Info("Completed:    %d", result.Completed)
	output.Info("Credits used: %d", result.CreditsUsed)

	output.Info("Successful results: %d", len(result.Data))
	for i, page := range result.Data {
		title := "(no title)"
		if page.Metadata != nil && page.Metadata.Title != nil {
			title = *page.Metadata.Title
		}
		output.Info("  [%d] SUCCESS — %s | Markdown length: %d chars", i+1, title, len(page.Markdown))
	}
}

// demo4IdempotencyKey demonstrates idempotency enforcement using AsyncBatchScrapeURLs.
// The first call with a unique key should succeed; the second call with the same
// key should return ErrConflict (HTTP 409).
func demo4IdempotencyKey(app *firecrawl.FirecrawlApp) {
	output.SubHeader("4. Idempotency Key Demo")

	urls := []string{
		"https://www.scrapethissite.com",
		"https://news.ycombinator.com",
	}

	key := fmt.Sprintf("demo-batch-%d", time.Now().UnixNano())
	output.Info("Idempotency key: %s", key)

	params := &firecrawl.BatchScrapeParams{
		ScrapeOptions: firecrawl.ScrapeParams{
			Formats:         []string{"markdown"},
			OnlyMainContent: output.Ptr(true),
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// First call — should succeed.
	output.Info("First call with key (expect success)...")
	resp, err := app.AsyncBatchScrapeURLs(ctx, urls, params, &key)
	if err != nil {
		output.Error("First call failed unexpectedly: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("First call succeeded — Job ID: %s", resp.ID)

	// Second call with the same key — should return ErrConflict (HTTP 409).
	output.Info("Second call with same key (expect conflict)...")
	_, err = app.AsyncBatchScrapeURLs(ctx, urls, params, &key)
	if err != nil {
		if errors.Is(err, firecrawl.ErrConflict) {
			output.Success("Got expected conflict error (HTTP 409) — idempotency key enforced correctly")
		} else {
			output.Warn("Got unexpected error type: %v", err)
			var apiErr *firecrawl.APIError
			if errors.As(err, &apiErr) {
				output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
			}
		}
	} else {
		output.Warn("Expected conflict error but second call succeeded — key may not have been reused")
	}
}
