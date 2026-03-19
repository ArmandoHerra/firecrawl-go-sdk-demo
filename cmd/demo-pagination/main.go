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
	output.Header("Pagination")
	apiKey := output.RequireAPIKey()

	app, err := firecrawl.NewFirecrawlApp(apiKey, "")
	if err != nil {
		output.Error("Failed to create client: %v", err)
		os.Exit(1)
	}

	demo1AutoPagination(app)
	time.Sleep(1 * time.Second)
	demo2PaginationLimits(app)
	time.Sleep(1 * time.Second)
	demo3ManualPagination(app)
	time.Sleep(1 * time.Second)
	demo4BatchPagination(app)
}

// waitForCrawl polls CheckCrawlStatus every 2 seconds until the job reaches
// "completed" or "failed". Returns the final CrawlStatusResponse or nil on error.
func waitForCrawl(app *firecrawl.FirecrawlApp, ctx context.Context, jobID string) *firecrawl.CrawlStatusResponse {
	for {
		if ctx.Err() != nil {
			output.Warn("Context cancelled while polling: %v", ctx.Err())
			return nil
		}

		time.Sleep(2 * time.Second)

		status, err := app.CheckCrawlStatus(ctx, jobID)
		if err != nil {
			output.Error("CheckCrawlStatus failed: %v", err)
			var apiErr *firecrawl.APIError
			if errors.As(err, &apiErr) {
				output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
			}
			return nil
		}

		output.Info("Status: %-12s  completed: %d / %d", status.Status, status.Completed, status.Total)

		if status.Status == "completed" || status.Status == "failed" {
			if status.Status == "failed" {
				output.Error("Crawl job failed")
				return nil
			}
			return status
		}
	}
}

// demo1AutoPagination starts an async crawl (limit: 20), waits for completion,
// then calls CheckCrawlStatus with AutoPaginate and MaxPages/MaxResults set.
// Shows the total number of results collected via auto-pagination.
func demo1AutoPagination(app *firecrawl.FirecrawlApp) {
	output.SubHeader("1. Auto-Pagination")

	url := "https://www.scrapethissite.com"
	output.Info("Starting async crawl: %s (limit: 20)", url)

	params := &firecrawl.CrawlParams{
		Limit: output.Ptr(20),
		ScrapeOptions: firecrawl.ScrapeParams{
			Formats:         []string{"markdown"},
			OnlyMainContent: output.Ptr(true),
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	crawlResp, err := app.AsyncCrawlURL(ctx, url, params, nil)
	if err != nil {
		output.Error("AsyncCrawlURL failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}

	jobID := crawlResp.ID
	output.Success("Crawl job started — ID: %s", jobID)
	output.Info("Waiting for crawl to complete...")

	finalStatus := waitForCrawl(app, ctx, jobID)
	if finalStatus == nil {
		return
	}
	output.Success("Crawl completed — Total: %d, Completed: %d", finalStatus.Total, finalStatus.Completed)

	output.Info("Fetching all pages with AutoPaginate (MaxPages: 5, MaxResults: 50)...")

	paginatedStatus, err := app.CheckCrawlStatus(ctx, jobID, &firecrawl.PaginationConfig{
		AutoPaginate: output.Ptr(true),
		MaxPages:     output.Ptr(5),
		MaxResults:   output.Ptr(50),
	})
	if err != nil {
		output.Error("CheckCrawlStatus (paginated) failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}

	output.Success("Auto-pagination complete — total results collected: %d", len(paginatedStatus.Data))
}

// demo2PaginationLimits starts an async crawl (limit: 20), waits for completion,
// then calls CheckCrawlStatus with MaxPages: 2 to demonstrate result truncation.
// Shows the returned result count vs total available.
func demo2PaginationLimits(app *firecrawl.FirecrawlApp) {
	output.SubHeader("2. Pagination Limits")

	url := "https://www.scrapethissite.com"
	output.Info("Starting async crawl: %s (limit: 20)", url)

	params := &firecrawl.CrawlParams{
		Limit: output.Ptr(20),
		ScrapeOptions: firecrawl.ScrapeParams{
			Formats:         []string{"markdown"},
			OnlyMainContent: output.Ptr(true),
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	crawlResp, err := app.AsyncCrawlURL(ctx, url, params, nil)
	if err != nil {
		output.Error("AsyncCrawlURL failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}

	jobID := crawlResp.ID
	output.Success("Crawl job started — ID: %s", jobID)
	output.Info("Waiting for crawl to complete...")

	finalStatus := waitForCrawl(app, ctx, jobID)
	if finalStatus == nil {
		return
	}
	output.Success("Crawl completed — Total: %d, Completed: %d", finalStatus.Total, finalStatus.Completed)

	output.Info("Fetching with MaxPages: 2 (should truncate results)...")

	limitedStatus, err := app.CheckCrawlStatus(ctx, jobID, &firecrawl.PaginationConfig{
		MaxPages: output.Ptr(2),
	})
	if err != nil {
		output.Error("CheckCrawlStatus (limited) failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}

	output.Info("Results returned: %d (total available: %d)", len(limitedStatus.Data), limitedStatus.Total)
	if len(limitedStatus.Data) < limitedStatus.Total {
		output.Warn("Results truncated — only %d of %d pages fetched due to MaxPages: 2 limit",
			len(limitedStatus.Data), limitedStatus.Total)
	} else {
		output.Info("All results fit within page limit — no truncation occurred")
	}
}

// demo3ManualPagination starts an async crawl (limit: 20), waits for completion,
// then manually paginates using the Next URL from each response page. Counts
// total pages traversed and total results across all pages.
func demo3ManualPagination(app *firecrawl.FirecrawlApp) {
	output.SubHeader("3. Manual Pagination")

	url := "https://www.scrapethissite.com"
	output.Info("Starting async crawl: %s (limit: 20)", url)

	params := &firecrawl.CrawlParams{
		Limit: output.Ptr(20),
		ScrapeOptions: firecrawl.ScrapeParams{
			Formats:         []string{"markdown"},
			OnlyMainContent: output.Ptr(true),
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	crawlResp, err := app.AsyncCrawlURL(ctx, url, params, nil)
	if err != nil {
		output.Error("AsyncCrawlURL failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}

	jobID := crawlResp.ID
	output.Success("Crawl job started — ID: %s", jobID)
	output.Info("Waiting for crawl to complete...")

	finalStatus := waitForCrawl(app, ctx, jobID)
	if finalStatus == nil {
		return
	}
	output.Success("Crawl completed — Total: %d, Completed: %d", finalStatus.Total, finalStatus.Completed)

	output.Info("Starting manual pagination (first page only — no pagination config)...")

	// First page — no pagination config.
	firstPage, err := app.CheckCrawlStatus(ctx, jobID)
	if err != nil {
		output.Error("CheckCrawlStatus (first page) failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}

	pageNum := 1
	totalResults := len(firstPage.Data)
	output.Info("Page %d: %d results", pageNum, len(firstPage.Data))

	if firstPage.Next == nil {
		output.Info("All results on single page")
		output.Success("Manual pagination complete — pages: %d, total results: %d", pageNum, totalResults)
		return
	}

	// Continue paginating using Next URLs.
	nextURL := *firstPage.Next
	for nextURL != "" {
		if ctx.Err() != nil {
			output.Warn("Context cancelled during manual pagination: %v", ctx.Err())
			return
		}

		page, err := app.GetCrawlStatusPage(ctx, nextURL)
		if err != nil {
			output.Error("GetCrawlStatusPage failed: %v", err)
			var apiErr *firecrawl.APIError
			if errors.As(err, &apiErr) {
				output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
			}
			return
		}

		pageNum++
		totalResults += len(page.Data)
		output.Info("Page %d: %d results", pageNum, len(page.Data))

		if page.Next == nil {
			break
		}
		nextURL = *page.Next
	}

	output.Success("Manual pagination complete — pages traversed: %d, total results: %d", pageNum, totalResults)
}

// demo4BatchPagination starts an async batch scrape with 5 URLs, waits for
// completion via polling, then calls CheckBatchScrapeStatus with AutoPaginate
// enabled to collect all results. Shows per-URL title and markdown length.
func demo4BatchPagination(app *firecrawl.FirecrawlApp) {
	output.SubHeader("4. Batch Pagination")

	urls := []string{
		"https://www.scrapethissite.com",
		"https://news.ycombinator.com",
		"https://httpbin.org",
		"https://example.com",
		"https://jsonplaceholder.typicode.com",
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
	output.Info("Polling for batch completion...")

	// Poll until completed or failed.
	for {
		if ctx.Err() != nil {
			output.Warn("Context cancelled while polling batch: %v", ctx.Err())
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

		output.Info("Status: %-12s  completed: %d / %d", status.Status, status.Completed, status.Total)

		if status.Status == "completed" || status.Status == "failed" {
			if status.Status == "failed" {
				output.Error("Batch scrape job failed")
				return
			}
			break
		}
	}

	output.Success("Batch scrape completed — fetching all results with AutoPaginate...")

	paginatedStatus, err := app.CheckBatchScrapeStatus(ctx, jobID, &firecrawl.PaginationConfig{
		AutoPaginate: output.Ptr(true),
	})
	if err != nil {
		output.Error("CheckBatchScrapeStatus (paginated) failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}

	output.Success("Batch pagination complete — total results: %d", len(paginatedStatus.Data))
	for i, page := range paginatedStatus.Data {
		title := "(no title)"
		if page.Metadata != nil && page.Metadata.Title != nil {
			title = *page.Metadata.Title
		}
		output.Info("  [%d] Title: %s | Markdown length: %d chars", i+1, title, len(page.Markdown))
	}
}
