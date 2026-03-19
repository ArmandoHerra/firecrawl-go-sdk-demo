package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	firecrawl "github.com/firewcrawl/firecrawl-go/v2"
	"github.com/ArmandoHerra/firecrawl-go-sdk-demo/internal/output"
)

func main() {
	output.Header("Error Handling")
	apiKey := output.RequireAPIKey()

	demo1InvalidKey()
	demo2BlockedURL(apiKey)
	demo3NoAPIKey()
	demo4IdempotencyConflict(apiKey)
	demo5ContextCancellation(apiKey)
	demo6FullErrorExtraction()
}

// demo1InvalidKey demonstrates that an invalid API key produces an ErrUnauthorized
// sentinel that can be detected via errors.Is and that errors.As extracts the APIError.
func demo1InvalidKey() {
	output.SubHeader("1. Invalid API Key → ErrUnauthorized")

	app, err := firecrawl.NewFirecrawlApp("invalid_key", "")
	if err != nil {
		output.Error("Unexpected constructor error: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	output.Info("Scraping with invalid key — expecting 401 Unauthorized")
	_, err = app.ScrapeURL(ctx, "https://www.scrapethissite.com", nil)
	if err == nil {
		output.Warn("Expected an error but got none")
		return
	}

	output.Success("Error received as expected: %v", err)
	output.Info("errors.Is(err, firecrawl.ErrUnauthorized) = %v", errors.Is(err, firecrawl.ErrUnauthorized))
	output.Info("errors.Is(err, firecrawl.ErrRateLimited)  = %v", errors.Is(err, firecrawl.ErrRateLimited))

	var apiErr *firecrawl.APIError
	if errors.As(err, &apiErr) {
		output.Info("APIError extracted — StatusCode: %d, Action: %q, Message: %q",
			apiErr.StatusCode, apiErr.Action, apiErr.Message)
	}
}

// demo2BlockedURL uses a valid client to scrape a URL that may be blocked or
// return an error. Both success and error outcomes are handled gracefully.
func demo2BlockedURL(apiKey string) {
	output.SubHeader("2. Potentially Blocked URL")

	app, err := firecrawl.NewFirecrawlApp(apiKey, "")
	if err != nil {
		output.Error("Failed to create client: %v", err)
		return
	}

	url := "https://facebook.com/fake-test"
	output.Info("Scraping: %s (may be blocked or return an error)", url)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := app.ScrapeURL(ctx, url, nil)
	if err != nil {
		output.Warn("Scrape returned an error (expected for blocked/restricted URLs)")
		output.Info("Error: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("APIError — StatusCode: %d, Action: %q, Message: %q",
				apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}

	output.Success("Scrape completed (URL was accessible)")
	if result.Metadata != nil && result.Metadata.Title != nil {
		output.Info("Title: %s", *result.Metadata.Title)
	}
	if result.Markdown != "" {
		output.Info("Markdown preview (200 chars):")
		output.ContentPreview(result.Markdown, 200)
	}
}

// demo3NoAPIKey demonstrates that constructing a client with no API key and no
// FIRECRAWL_API_KEY env var returns ErrNoAPIKey directly from the constructor.
func demo3NoAPIKey() {
	output.SubHeader("3. No API Key → ErrNoAPIKey")

	// Save and temporarily unset the env var so NewFirecrawlApp cannot fall back to it.
	saved := os.Getenv("FIRECRAWL_API_KEY")
	os.Unsetenv("FIRECRAWL_API_KEY")
	defer func() {
		if saved != "" {
			os.Setenv("FIRECRAWL_API_KEY", saved)
		}
	}()

	output.Info("Calling NewFirecrawlApp(\"\", \"\") with FIRECRAWL_API_KEY unset")
	_, err := firecrawl.NewFirecrawlApp("", "")
	if err == nil {
		output.Warn("Expected ErrNoAPIKey but got no error")
		return
	}

	output.Success("Error received as expected: %v", err)
	output.Info("errors.Is(err, firecrawl.ErrNoAPIKey) = %v", errors.Is(err, firecrawl.ErrNoAPIKey))
}

// demo4IdempotencyConflict shows that reusing an idempotency key for a second
// AsyncCrawlURL call returns ErrConflict (HTTP 409).
func demo4IdempotencyConflict(apiKey string) {
	output.SubHeader("4. Idempotency Key Conflict → ErrConflict")

	app, err := firecrawl.NewFirecrawlApp(apiKey, "")
	if err != nil {
		output.Error("Failed to create client: %v", err)
		return
	}

	key := fmt.Sprintf("demo-errors-%d", time.Now().UnixNano())
	output.Info("Generated idempotency key: %s", key)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	output.Info("First AsyncCrawlURL call with key — expecting success")
	_, err = app.AsyncCrawlURL(ctx, "https://www.scrapethissite.com", &firecrawl.CrawlParams{
		Limit: output.Ptr(5),
	}, &key)
	if err != nil {
		output.Error("First call failed unexpectedly: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("APIError — StatusCode: %d, Action: %q, Message: %q",
				apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("First call succeeded")

	time.Sleep(1 * time.Second)

	output.Info("Second AsyncCrawlURL call with same key — expecting 409 Conflict")
	_, err = app.AsyncCrawlURL(ctx, "https://www.scrapethissite.com", &firecrawl.CrawlParams{
		Limit: output.Ptr(5),
	}, &key)
	if err == nil {
		output.Warn("Expected ErrConflict but got no error")
		return
	}

	output.Success("Error received as expected: %v", err)
	output.Info("errors.Is(err, firecrawl.ErrConflict) = %v", errors.Is(err, firecrawl.ErrConflict))

	var apiErr *firecrawl.APIError
	if errors.As(err, &apiErr) {
		output.Info("APIError — StatusCode: %d, Action: %q, Message: %q",
			apiErr.StatusCode, apiErr.Action, apiErr.Message)
	}
}

// demo5ContextCancellation shows that a context that is already expired before
// the HTTP call results in a context-related error string from the SDK.
func demo5ContextCancellation(apiKey string) {
	output.SubHeader("5. Context Cancellation / Deadline Exceeded")

	app, err := firecrawl.NewFirecrawlApp(apiKey, "")
	if err != nil {
		output.Error("Failed to create client: %v", err)
		return
	}

	output.Info("Creating 1ms context timeout, then waiting 2ms before calling ScrapeURL")
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	// Ensure the deadline has passed before issuing the request.
	time.Sleep(2 * time.Millisecond)

	_, err = app.ScrapeURL(ctx, "https://www.scrapethissite.com", nil)
	if err == nil {
		output.Warn("Expected a context error but got none")
		return
	}

	output.Success("Error received as expected: %v", err)

	errStr := err.Error()
	if strings.Contains(errStr, "context deadline exceeded") || strings.Contains(errStr, "context canceled") {
		output.Info("Error contains expected context message — confirmed context propagation")
	} else {
		output.Info("Error string does not mention context deadline/canceled (may be wrapped): %q", errStr)
	}
}

// demo6FullErrorExtraction demonstrates the complete error extraction pattern:
// errors.As to get full APIError fields, plus a switch on sentinel errors to
// choose a recovery action.
func demo6FullErrorExtraction() {
	output.SubHeader("6. Full Error Extraction Pattern")

	app, err := firecrawl.NewFirecrawlApp("invalid_key", "")
	if err != nil {
		output.Error("Unexpected constructor error: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	output.Info("Scraping with invalid key to trigger structured error extraction")
	_, err = app.ScrapeURL(ctx, "https://www.scrapethissite.com", nil)
	if err == nil {
		output.Warn("Expected an error but got none")
		return
	}

	// Full APIError extraction.
	var apiErr *firecrawl.APIError
	if errors.As(err, &apiErr) {
		output.Info("--- APIError fields ---")
		output.Info("  StatusCode : %d", apiErr.StatusCode)
		output.Info("  Message    : %s", apiErr.Message)
		output.Info("  Action     : %s", apiErr.Action)
	}

	// Sentinel-based recovery decision.
	output.Info("--- Recovery decision ---")
	switch {
	case errors.Is(err, firecrawl.ErrUnauthorized):
		output.Warn("Action: check API key — current key is invalid or revoked")
	case errors.Is(err, firecrawl.ErrRateLimited):
		output.Warn("Action: wait and retry — backing off before next request")
	case errors.Is(err, firecrawl.ErrPaymentRequired):
		output.Warn("Action: add credits — account has insufficient balance")
	default:
		output.Warn("Action: investigate — unexpected error type: %v", err)
	}
}
