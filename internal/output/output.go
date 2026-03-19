// Package output provides shared ANSI-colored terminal formatting utilities
// for all demo commands. Zero external dependencies — stdlib only.
package output

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// ANSI color escape codes.
const (
	Reset  = "\033[0m"
	Bold   = "\033[1m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Cyan   = "\033[36m"
	Gray   = "\033[90m"
)

// Header prints a bold section header for a demo command.
func Header(title string) {
	line := "══════════════════════════════════════════════════════"
	fmt.Fprintf(os.Stdout, "%s%s%s\n", Bold, line, Reset)
	fmt.Fprintf(os.Stdout, "%s  DEMO: %s%s\n", Bold, title, Reset)
	fmt.Fprintf(os.Stdout, "%s%s%s\n", Bold, line, Reset)
}

// SubHeader prints a cyan sub-section header.
func SubHeader(title string) {
	fmt.Fprintf(os.Stdout, "\n%s── %s ──────────────────────────────────%s\n", Cyan, title, Reset)
}

// Info prints a blue informational message.
func Info(msg string, args ...any) {
	formatted := fmt.Sprintf(msg, args...)
	fmt.Fprintf(os.Stdout, "%sℹ  %s%s\n", Blue, formatted, Reset)
}

// Success prints a green success message.
func Success(msg string, args ...any) {
	formatted := fmt.Sprintf(msg, args...)
	fmt.Fprintf(os.Stdout, "%s✓  %s%s\n", Green, formatted, Reset)
}

// Warn prints a yellow warning message.
func Warn(msg string, args ...any) {
	formatted := fmt.Sprintf(msg, args...)
	fmt.Fprintf(os.Stdout, "%s⚠  %s%s\n", Yellow, formatted, Reset)
}

// Error prints a red error message.
func Error(msg string, args ...any) {
	formatted := fmt.Sprintf(msg, args...)
	fmt.Fprintf(os.Stdout, "%s✗  %s%s\n", Red, formatted, Reset)
}

// JSON pretty-prints a value as indented JSON, labeled with Info formatting.
// Marshal errors are handled gracefully — printed as an error, no panic.
func JSON(label string, v any) {
	Info(label)
	data, err := json.MarshalIndent(v, "  ", "  ")
	if err != nil {
		Error("Failed to marshal JSON: %v", err)
		return
	}
	fmt.Fprintf(os.Stdout, "  %s\n", string(data))
}

// Separator prints a horizontal divider line.
func Separator() {
	fmt.Fprintf(os.Stdout, "%s────────────────────────────────────────────────%s\n", Gray, Reset)
}

// Truncate shortens s to at most maxLen bytes, appending "..." if truncated.
// If len(s) <= maxLen the original string is returned unchanged.
func Truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// Duration formats a time.Duration as a human-readable string:
//   - sub-second:  "500ms"
//   - sub-minute:  "1.5s"
//   - minute+:     "2m15s"
func Duration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	minutes := int(d.Minutes())
	seconds := int(d.Seconds()) % 60
	return fmt.Sprintf("%dm%ds", minutes, seconds)
}

// RequireAPIKey reads the FIRECRAWL_API_KEY environment variable and returns
// it. If the variable is not set, it prints a helpful message and exits with
// code 1.
func RequireAPIKey() string {
	key := os.Getenv("FIRECRAWL_API_KEY")
	if key == "" {
		Error("No API key found. Set FIRECRAWL_API_KEY environment variable.")
		Info("Get your API key at https://firecrawl.dev")
		os.Exit(1)
	}
	return key
}

// Ptr returns a pointer to v. Useful for building SDK request structs that
// require pointer fields.
func Ptr[T any](v T) *T {
	return &v
}

// ContentPreview renders content inside a box-drawing border, truncated to
// maxLen bytes before rendering.
func ContentPreview(content string, maxLen int) {
	content = Truncate(content, maxLen)
	lines := strings.Split(content, "\n")

	top := "┌────────────────────────────────────────────────"
	bot := "└────────────────────────────────────────────────"

	fmt.Fprintln(os.Stdout, top)
	for _, line := range lines {
		fmt.Fprintf(os.Stdout, "│ %s\n", line)
	}
	fmt.Fprintln(os.Stdout, bot)
}
