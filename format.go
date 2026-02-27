package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/fatih/color"
	"gopkg.in/yaml.v3"
)

var (
	boldCyan   = color.New(color.Bold, color.FgCyan)
	boldGreen  = color.New(color.Bold, color.FgGreen)
	boldYellow = color.New(color.Bold, color.FgYellow)
	boldRed    = color.New(color.Bold, color.FgRed)
	bold       = color.New(color.Bold)
	dimGray    = color.New(color.FgHiBlack)
)

func printSuccess(msg string) { boldGreen.Printf("✓ %s\n", msg) }
func printError(msg string)   { boldRed.Printf("✗ %s\n", msg) }
func printWarn(msg string)    { boldYellow.Printf("⚠  %s\n", msg) }

// printOutput renders data in the format specified by --format flag.
func printOutput(data any) error {
	switch outputFmt {
	case "json":
		return printJSON(data)
	case "yaml":
		return printYAML(data)
	default:
		// callers handle table rendering themselves
		return nil
	}
}

func printJSON(data any) error {
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}

func printYAML(data any) error {
	b, err := yaml.Marshal(data)
	if err != nil {
		return err
	}
	fmt.Print(string(b))
	return nil
}

// printTable renders a table. headers is the header row; rows are data rows.
func printTable(headers []string, rows [][]string) {
	// Compute column widths
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	// Header
	var sb strings.Builder
	for i, h := range headers {
		bold.Fprintf(&sb, "%-*s", widths[i]+2, h)
	}
	fmt.Println(sb.String())

	// Separator
	total := 0
	for _, w := range widths {
		total += w + 2
	}
	dimGray.Println(strings.Repeat("─", total))

	// Rows
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) {
				fmt.Printf("%-*s", widths[i]+2, cell)
			}
		}
		fmt.Println()
	}
}

// fmtTime parses an ISO time string and returns a human-readable form.
func fmtTime(s string) string {
	if s == "" {
		return ""
	}
	s = strings.Replace(s, "Z", "+00:00", 1)
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return s
	}
	return t.Format("2006-01-02 15:04")
}

// truncate truncates s to max n runes, appending "…" if truncated.
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

