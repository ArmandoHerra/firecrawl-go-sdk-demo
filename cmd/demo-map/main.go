package main

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	firecrawl "github.com/firewcrawl/firecrawl-go/v2"
	"github.com/ArmandoHerra/firecrawl-go-sdk-demo/internal/output"
)

func main() {
	output.Header("Map URL")
	apiKey := output.RequireAPIKey()

	app, err := firecrawl.NewFirecrawlApp(apiKey, "")
	if err != nil {
		output.Error("Failed to create client: %v", err)
		os.Exit(1)
	}

	demo1BasicMap(app)
	time.Sleep(1 * time.Second)
	demo2SearchFilter(app)
	time.Sleep(1 * time.Second)
	demo3Subdomains(app)
	time.Sleep(1 * time.Second)
	demo4SitemapControl(app)
}

// demo1BasicMap demonstrates a minimal map with no parameters — just a URL.
// Shows total links found and the first 10 links with optional titles.
func demo1BasicMap(app *firecrawl.FirecrawlApp) {
	output.SubHeader("1. Basic Map")

	url := "https://www.scrapethissite.com"
	output.Info("Mapping: %s", url)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	start := time.Now()
	result, err := app.MapURL(ctx, url, nil)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Map failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("Map completed in %s", output.Duration(elapsed))

	if len(result.Links) == 0 {
		output.Warn("No links found")
		return
	}

	output.Info("Total links found: %d", len(result.Links))

	limit := 10
	if len(result.Links) < limit {
		limit = len(result.Links)
	}
	output.Info("First %d links:", limit)
	for i := 0; i < limit; i++ {
		link := result.Links[i]
		if link.Title != nil {
			output.Info("  [%d] %s (%s)", i+1, link.URL, *link.Title)
		} else {
			output.Info("  [%d] %s", i+1, link.URL)
		}
	}
}

// demo2SearchFilter demonstrates filtering the map results by a search term.
// Shows only links matching the search query, with a zero-result fallback message.
func demo2SearchFilter(app *firecrawl.FirecrawlApp) {
	output.SubHeader("2. Search Filter")

	url := "https://www.scrapethissite.com"
	output.Info("Mapping: %s (search: sandbox, limit: 20)", url)

	params := &firecrawl.MapParams{
		Search: output.Ptr("sandbox"),
		Limit:  output.Ptr(20),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	start := time.Now()
	result, err := app.MapURL(ctx, url, params)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Map failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("Map completed in %s", output.Duration(elapsed))

	if len(result.Links) == 0 {
		output.Warn("No links matching search term")
		return
	}

	output.Info("Filtered links found: %d", len(result.Links))
	for i, link := range result.Links {
		if link.Title != nil {
			output.Info("  [%d] %s (%s)", i+1, link.URL, *link.Title)
		} else {
			output.Info("  [%d] %s", i+1, link.URL)
		}
	}
}

// demo3Subdomains demonstrates including subdomain links in the map results.
// Notes any subdomain links discovered beyond the primary domain.
func demo3Subdomains(app *firecrawl.FirecrawlApp) {
	output.SubHeader("3. Include Subdomains")

	url := "https://www.scrapethissite.com"
	output.Info("Mapping: %s (includeSubdomains: true, limit: 50)", url)

	params := &firecrawl.MapParams{
		IncludeSubdomains: output.Ptr(true),
		Limit:             output.Ptr(50),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	start := time.Now()
	result, err := app.MapURL(ctx, url, params)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Map failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("Map completed in %s", output.Duration(elapsed))

	if len(result.Links) == 0 {
		output.Warn("No links found")
		return
	}

	output.Info("Links found: %d", len(result.Links))

	var subdomainLinks []firecrawl.MapLink
	primaryDomain := "www.scrapethissite.com"
	for _, link := range result.Links {
		if !strings.Contains(link.URL, primaryDomain) && strings.Contains(link.URL, "scrapethissite.com") {
			subdomainLinks = append(subdomainLinks, link)
		}
	}

	if len(subdomainLinks) > 0 {
		output.Info("Subdomain links found: %d", len(subdomainLinks))
		for i, link := range subdomainLinks {
			if link.Title != nil {
				output.Info("  [%d] %s (%s)", i+1, link.URL, *link.Title)
			} else {
				output.Info("  [%d] %s", i+1, link.URL)
			}
		}
	} else {
		output.Info("No subdomain links found beyond primary domain")
	}
}

// demo4SitemapControl demonstrates restricting map results to sitemap-sourced URLs only.
// Shows URLs discovered exclusively through the sitemap.
func demo4SitemapControl(app *firecrawl.FirecrawlApp) {
	output.SubHeader("4. Sitemap Control")

	url := "https://www.scrapethissite.com"
	output.Info("Mapping: %s (sitemap: only, limit: 100)", url)

	params := &firecrawl.MapParams{
		Sitemap: output.Ptr("only"),
		Limit:   output.Ptr(100),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	start := time.Now()
	result, err := app.MapURL(ctx, url, params)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Map failed: %v", err)
		var apiErr *firecrawl.APIError
		if errors.As(err, &apiErr) {
			output.Info("  HTTP %d during %s: %s", apiErr.StatusCode, apiErr.Action, apiErr.Message)
		}
		return
	}
	output.Success("Map completed in %s", output.Duration(elapsed))

	if len(result.Links) == 0 {
		output.Warn("No links found")
		return
	}

	output.Info("Sitemap-sourced URLs found: %d", len(result.Links))
	limit := 10
	if len(result.Links) < limit {
		limit = len(result.Links)
	}
	output.Info("First %d sitemap URLs:", limit)
	for i := 0; i < limit; i++ {
		link := result.Links[i]
		if link.Title != nil {
			output.Info("  [%d] %s (%s)", i+1, link.URL, *link.Title)
		} else {
			output.Info("  [%d] %s", i+1, link.URL)
		}
	}
}
