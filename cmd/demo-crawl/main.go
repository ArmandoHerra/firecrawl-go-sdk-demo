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
	output.Header("Crawl")
	apiKey := output.RequireAPIKey()

	app, err := firecrawl.NewFirecrawlApp(apiKey, "")
	if err != nil {
		output.Error("Failed to create client: %v", err)
		os.Exit(1)
	}

	demo1SyncCrawl(app)
	time.Sleep(1 * time.Second)
	demo2AdvancedOptions(app)
	time.Sleep(1 * time.Second)
	demo3AsyncCrawl(app)
	time.Sleep(1 * time.Second)
	demo4CancelCrawl(app)
}

// demo1SyncCrawl demonstrates a synchronous crawl with a page limit and path exclusions.
// CrawlURL blocks until the job completes, then shows total/completed/credits and
// the first page's title and markdown preview.
func demo1SyncCrawl(app *firecrawl.FirecrawlApp) {
	output.SubHeader("1. Sync Crawl")

	url := "https://www.scrapethissite.com"
	output.Info("Crawling: %s (limit: 5, excludePaths: blog/*)", url)

	params := &firecrawl.CrawlParams{
		Limit:        output.Ptr(5),
		ExcludePaths: []string{"blog/*"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	start := time.Now()
	result, err := app.CrawlURL(ctx, url, params, nil)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Crawl failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("Crawl completed in %s", output.Duration(elapsed))

	output.Info("Status:       %s", result.Status)
	output.Info("Total:        %d", result.Total)
	output.Info("Completed:    %d", result.Completed)
	output.Info("Credits used: %d", result.CreditsUsed)

	if len(result.Data) == 0 {
		output.Warn("No pages crawled")
		return
	}

	first := result.Data[0]
	if first.Metadata != nil && first.Metadata.Title != nil {
		output.Info("First page title: %s", *first.Metadata.Title)
	}
	if first.Markdown != "" {
		output.Info("First page markdown preview (500 chars):")
		output.ContentPreview(first.Markdown, 500)
	}
}

// demo2AdvancedOptions demonstrates a sync crawl with depth control, sitemap inclusion,
// path filtering, and ScrapeOptions requesting multiple formats per page.
func demo2AdvancedOptions(app *firecrawl.FirecrawlApp) {
	output.SubHeader("2. Advanced Crawl Options")

	url := "https://www.scrapethissite.com"
	output.Info("Crawling: %s (limit: 3, depth: 2, formats: markdown/html/links)", url)

	params := &firecrawl.CrawlParams{
		Limit:             output.Ptr(3),
		MaxDiscoveryDepth: output.Ptr(2),
		CrawlEntireDomain: output.Ptr(false),
		Sitemap:           output.Ptr("include"),
		IncludePaths:      []string{"/"},
		ScrapeOptions: firecrawl.ScrapeParams{
			Formats:         []string{"markdown", "html", "links"},
			OnlyMainContent: output.Ptr(true),
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	start := time.Now()
	result, err := app.CrawlURL(ctx, url, params, nil)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Crawl failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("Crawl completed in %s", output.Duration(elapsed))

	output.Info("Pages crawled: %d / %d", result.Completed, result.Total)

	for i, page := range result.Data {
		title := "(no title)"
		if page.Metadata != nil && page.Metadata.Title != nil {
			title = *page.Metadata.Title
		}
		output.Info("  [%d] %s — links: %d", i+1, title, len(page.Links))
		if page.HTML != "" {
			output.Info("  HTML preview (100 chars):")
			output.ContentPreview(output.Truncate(page.HTML, 100), 100)
		}
	}
}

// demo3AsyncCrawl starts a crawl job with AsyncCrawlURL, then polls CheckCrawlStatus
// every 2 seconds until the job reaches "completed" or "failed". Shows progress on
// each iteration and a results summary on completion.
func demo3AsyncCrawl(app *firecrawl.FirecrawlApp) {
	output.SubHeader("3. Async Crawl with Status Polling")

	url := "https://www.scrapethissite.com"
	output.Info("Starting async crawl: %s (limit: 5)", url)

	params := &firecrawl.CrawlParams{
		Limit: output.Ptr(5),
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

	for {
		if ctx.Err() != nil {
			output.Warn("Context cancelled while polling: %v", ctx.Err())
			return
		}

		time.Sleep(2 * time.Second)

		status, err := app.CheckCrawlStatus(ctx, jobID)
		if err != nil {
			output.Error("CheckCrawlStatus failed: %v", err)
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
				output.Error("Crawl job failed")
				return
			}
			output.Success("Crawl job completed")
			output.Info("Total pages: %d  Credits used: %d", status.Total, status.CreditsUsed)
			output.Info("Pages in result set: %d", len(status.Data))
			for i, page := range status.Data {
				title := "(no title)"
				if page.Metadata != nil && page.Metadata.Title != nil {
					title = *page.Metadata.Title
				}
				output.Info("  [%d] %s", i+1, title)
			}
			return
		}
	}
}

// demo4CancelCrawl starts a large async crawl, waits 3 seconds, then cancels it
// with CancelCrawlJob. Shows the cancellation response and checks the final status.
func demo4CancelCrawl(app *firecrawl.FirecrawlApp) {
	output.SubHeader("4. Cancel Crawl Job")

	url := "https://www.scrapethissite.com"
	output.Info("Starting async crawl to cancel: %s (limit: 100)", url)

	params := &firecrawl.CrawlParams{
		Limit: output.Ptr(100),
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
	output.Info("Waiting 3 seconds before cancelling...")
	time.Sleep(3 * time.Second)

	cancelStatus, err := app.CancelCrawlJob(ctx, jobID)
	if err != nil {
		output.Error("CancelCrawlJob failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("Cancellation response status: %s", cancelStatus)

	time.Sleep(1 * time.Second)

	finalStatus, err := app.CheckCrawlStatus(ctx, jobID)
	if err != nil {
		output.Error("CheckCrawlStatus after cancel failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Info("Final status after cancellation: %s (completed: %d / %d)",
		finalStatus.Status, finalStatus.Completed, finalStatus.Total)
}
