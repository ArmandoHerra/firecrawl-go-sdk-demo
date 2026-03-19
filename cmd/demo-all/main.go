package main

import (
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/ArmandoHerra/firecrawl-go-sdk-demo/internal/output"
)

type demoResult struct {
	name     string
	passed   bool
	duration time.Duration
	err      error
}

func main() {
	output.Header("Run All Demos")
	output.RequireAPIKey() // Validate key before starting

	demos := []string{
		"demo-client",
		"demo-scrape",
		"demo-map",
		"demo-search",
		"demo-crawl",
		"demo-batch",
		"demo-extract",
		"demo-errors",
		"demo-pagination",
	}

	var results []demoResult

	for _, name := range demos {
		output.Separator()
		output.Info("Running %s...", name)
		start := time.Now()

		cmd := exec.Command("go", "run", fmt.Sprintf("./cmd/%s", name))
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Env = os.Environ()

		err := cmd.Run()
		elapsed := time.Since(start)

		result := demoResult{name: name, duration: elapsed}
		if err != nil {
			result.passed = false
			result.err = err
			output.Error("%s failed in %s: %v", name, output.Duration(elapsed), err)
		} else {
			result.passed = true
			output.Success("%s completed in %s", name, output.Duration(elapsed))
		}
		results = append(results, result)
	}

	// Print summary
	output.Separator()
	output.Header("Demo Suite Summary")

	passed := 0
	var totalDuration time.Duration
	for _, r := range results {
		status := "✓ PASS"
		if !r.passed {
			status = "✗ FAIL"
		}
		if r.passed {
			passed++
		}
		totalDuration += r.duration
		fmt.Printf("  %-20s %s  %s\n", r.name, status, output.Duration(r.duration))
	}

	output.Separator()
	fmt.Printf("  Total: %d/%d passed  %s\n", passed, len(results), output.Duration(totalDuration))

	if passed < len(results) {
		os.Exit(1)
	}
}
