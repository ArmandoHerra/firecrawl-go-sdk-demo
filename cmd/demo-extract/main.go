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
	output.Header("Extract")
	apiKey := output.RequireAPIKey()

	app, err := firecrawl.NewFirecrawlApp(apiKey, "")
	if err != nil {
		output.Error("Failed to create client: %v", err)
		os.Exit(1)
	}

	demo1BasicExtract(app)
	time.Sleep(1 * time.Second)
	demo2MultiURL(app)
	time.Sleep(1 * time.Second)
	demo3AsyncExtract(app)
	time.Sleep(1 * time.Second)
	demo4WebSearch(app)
}

// demo1BasicExtract demonstrates a synchronous extract using Extract().
// Passes a single URL with a prompt and JSON schema, then shows the
// extracted structured data and credits used.
func demo1BasicExtract(app *firecrawl.FirecrawlApp) {
	output.SubHeader("1. Basic Extract")

	urls := []string{"https://www.scrapethissite.com"}
	output.Info("Extracting from: %s", urls[0])

	prompt := "Extract the site name, description, and main features"
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"site_name": map[string]any{
				"type": "string",
			},
			"description": map[string]any{
				"type": "string",
			},
			"features": map[string]any{
				"type":  "array",
				"items": map[string]any{"type": "string"},
			},
		},
	}

	params := &firecrawl.ExtractParams{
		Prompt: output.Ptr(prompt),
		Schema: schema,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	start := time.Now()
	result, err := app.Extract(ctx, urls, params)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Extract failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("Extract completed in %s", output.Duration(elapsed))

	if len(result.Data) == 0 {
		output.Warn("No data extracted")
		return
	}

	output.JSON("Extracted Data", result.Data)
	output.Info("Credits used: %d", result.CreditsUsed)
}

// demo2MultiURL demonstrates extracting structured data from multiple URLs in
// a single Extract() call. Shows the combined result set as JSON.
func demo2MultiURL(app *firecrawl.FirecrawlApp) {
	output.SubHeader("2. Multi-URL Extract")

	urls := []string{
		"https://news.ycombinator.com",
		"https://www.scrapethissite.com",
	}
	output.Info("Extracting from %d URLs", len(urls))
	for i, u := range urls {
		output.Info("  [%d] %s", i+1, u)
	}

	prompt := "Extract the page title and main purpose"
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"title": map[string]any{
				"type": "string",
			},
			"purpose": map[string]any{
				"type": "string",
			},
		},
	}

	params := &firecrawl.ExtractParams{
		Prompt: output.Ptr(prompt),
		Schema: schema,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	start := time.Now()
	result, err := app.Extract(ctx, urls, params)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Extract failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("Multi-URL extract completed in %s", output.Duration(elapsed))

	if len(result.Data) == 0 {
		output.Warn("No data extracted")
		return
	}

	output.JSON("Combined Extracted Data", result.Data)
	output.Info("Credits used: %d", result.CreditsUsed)
}

// demo3AsyncExtract demonstrates an asynchronous extract using AsyncExtract().
// Starts the job, retrieves the job ID, then polls CheckExtractStatus every
// 2 seconds until the job reaches "completed" or "failed". Note: the
// in-progress status is "processing" (not "scraping" like crawl/batch).
func demo3AsyncExtract(app *firecrawl.FirecrawlApp) {
	output.SubHeader("3. Async Extract with Status Polling")

	urls := []string{"https://www.scrapethissite.com"}
	output.Info("Starting async extract: %s", urls[0])

	prompt := "Extract the site name, description, and main features"
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"site_name": map[string]any{
				"type": "string",
			},
			"description": map[string]any{
				"type": "string",
			},
			"features": map[string]any{
				"type":  "array",
				"items": map[string]any{"type": "string"},
			},
		},
	}

	params := &firecrawl.ExtractParams{
		Prompt: output.Ptr(prompt),
		Schema: schema,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	extractResp, err := app.AsyncExtract(ctx, urls, params)
	if err != nil {
		output.Error("AsyncExtract failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}

	jobID := extractResp.ID
	output.Success("Extract job started — ID: %s", jobID)

	for {
		if ctx.Err() != nil {
			output.Warn("Context cancelled while polling: %v", ctx.Err())
			return
		}

		time.Sleep(2 * time.Second)

		status, err := app.CheckExtractStatus(ctx, jobID)
		if err != nil {
			output.Error("CheckExtractStatus failed: %v", err)
			var apiErr *firecrawl.APIError
			if errors.As(err, &apiErr) {
				output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
			}
			return
		}

		output.Info("Status: %-12s  credits: %d", status.Status, status.CreditsUsed)

		if status.Status == "completed" || status.Status == "failed" {
			if status.Status == "failed" {
				output.Error("Extract job failed")
				return
			}
			output.Success("Extract job completed")
			if len(status.Data) == 0 {
				output.Warn("No data extracted")
				return
			}
			output.JSON("Extracted Data", status.Data)
			output.Info("Credits used: %d", status.CreditsUsed)
			return
		}
	}
}

// demo4WebSearch demonstrates extract with web search augmentation enabled via
// EnableWebSearch. This allows the extractor to supplement page content with
// live web search results, enriching the extracted data.
func demo4WebSearch(app *firecrawl.FirecrawlApp) {
	output.SubHeader("4. Extract with Web Search")

	urls := []string{"https://www.scrapethissite.com"}
	output.Info("Extracting with web search enabled: %s", urls[0])

	prompt := "What is this website about and who created it?"
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"about": map[string]any{
				"type": "string",
			},
			"creator": map[string]any{
				"type": "string",
			},
		},
	}

	params := &firecrawl.ExtractParams{
		Prompt:          output.Ptr(prompt),
		Schema:          schema,
		EnableWebSearch: output.Ptr(true),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	start := time.Now()
	result, err := app.Extract(ctx, urls, params)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Extract failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("Web-search-enriched extract completed in %s", output.Duration(elapsed))

	if len(result.Data) == 0 {
		output.Warn("No data extracted")
		return
	}

	output.JSON("Enriched Extracted Data", result.Data)
	output.Info("Credits used: %d", result.CreditsUsed)
}
