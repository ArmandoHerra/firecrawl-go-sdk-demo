package main

import (
	"context"
	"time"

	firecrawl "github.com/firewcrawl/firecrawl-go/v2"
	"github.com/ArmandoHerra/firecrawl-go-sdk-demo/internal/output"
)

func main() {
	output.Header("Client Configuration")

	apiKey := output.RequireAPIKey()

	demo1DefaultConstructor(apiKey)
	time.Sleep(1 * time.Second)
	demo2FunctionalOptions(apiKey)
	time.Sleep(1 * time.Second)
	demo3EnvVarFallback()
	demo4SecurityFeatures(apiKey)
	time.Sleep(1 * time.Second)
	demo5ConnectivityTest(apiKey)
}

// demo1DefaultConstructor demonstrates creating a client with NewFirecrawlApp
// using only an API key, relying on defaults for all other settings.
func demo1DefaultConstructor(apiKey string) {
	output.SubHeader("1. Default Constructor")
	app, err := firecrawl.NewFirecrawlApp(apiKey, "")
	if err != nil {
		output.Error("Failed to create client: %v", err)
		return
	}
	output.Success("Client created with default settings")
	output.Info("API URL: %s", app.APIURL)
	output.Info("Version: %s", app.Version)
	output.Info("String(): %s", app.String())
}

// demo2FunctionalOptions demonstrates creating a client with
// NewFirecrawlAppWithOptions using functional options for fine-grained control.
func demo2FunctionalOptions(apiKey string) {
	output.SubHeader("2. Functional Options Constructor")
	app, err := firecrawl.NewFirecrawlAppWithOptions(
		apiKey,
		"",
		firecrawl.WithTimeout(30*time.Second),
		firecrawl.WithUserAgent("demo-app/1.0"),
		firecrawl.WithMaxIdleConns(50),
		firecrawl.WithMaxIdleConnsPerHost(5),
	)
	if err != nil {
		output.Error("Failed to create client: %v", err)
		return
	}
	output.Success("Client created with custom functional options")
	output.Info("API URL: %s", app.APIURL)
	output.Info("Custom settings applied — timeout: 30s, user-agent: demo-app/1.0, maxIdleConns: 50, maxIdleConnsPerHost: 5")
	output.Info("String(): %s", app.String())
}

// demo3EnvVarFallback demonstrates that passing empty strings to NewFirecrawlApp
// triggers automatic fallback to FIRECRAWL_API_KEY and FIRECRAWL_API_URL env vars.
func demo3EnvVarFallback() {
	output.SubHeader("3. Environment Variable Fallback")
	// Passing empty strings — SDK resolves from FIRECRAWL_API_KEY / FIRECRAWL_API_URL.
	app, err := firecrawl.NewFirecrawlApp("", "")
	if err != nil {
		output.Error("Env var fallback failed (FIRECRAWL_API_KEY not set): %v", err)
		return
	}
	output.Success("Client created via environment variable fallback")
	output.Info("Resolved API URL: %s", app.APIURL)
}

// demo4SecurityFeatures demonstrates the API key security model:
// - APIKey() accessor returns the full key (useful for programmatic use)
// - String() returns a redacted representation safe for logging
// - app.apiKey is unexported — cannot be accessed directly outside the package
func demo4SecurityFeatures(apiKey string) {
	output.SubHeader("4. Security Features")
	app, err := firecrawl.NewFirecrawlApp(apiKey, "")
	if err != nil {
		output.Error("Failed to create client: %v", err)
		return
	}

	// Mask the middle portion of the key for safe terminal display.
	fullKey := app.APIKey()
	masked := maskAPIKey(fullKey)
	output.Info("APIKey() returns full key (masked for display): %s", masked)
	output.Info("String() returns redacted form: %s", app.String())
	output.Info("app.apiKey is unexported — accessing it directly outside the package causes a compile error")
}

// maskAPIKey shows the first 5 and last 3 characters of key with ... in the middle.
// For short keys (fewer than 9 chars) the entire key is replaced with ***.
func maskAPIKey(key string) string {
	const minLen = 9 // 5 prefix + 3 suffix + at least 1 middle char
	if len(key) < minLen {
		return "***"
	}
	return key[:5] + "..." + key[len(key)-3:]
}

// demo5ConnectivityTest verifies end-to-end API connectivity by calling MapURL,
// a lightweight endpoint that returns a list of links for a given URL.
func demo5ConnectivityTest(apiKey string) {
	output.SubHeader("5. Connectivity Test")
	app, err := firecrawl.NewFirecrawlApp(apiKey, "")
	if err != nil {
		output.Error("Failed to create client: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	start := time.Now()
	result, err := app.MapURL(ctx, "https://www.scrapethissite.com", nil)
	elapsed := time.Since(start)

	if err != nil {
		output.Error("Connectivity test failed: %v", err)
		return
	}
	output.Success("API connectivity confirmed in %s", output.Duration(elapsed))
	output.Info("MapURL returned %d links", len(result.Links))
}
