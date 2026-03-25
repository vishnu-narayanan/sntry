package output

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

type Format string

const (
	FormatTable   Format = "table"
	FormatJSON    Format = "json"
	FormatCompact Format = "compact"
)

// LevelColor returns ANSI color code for a severity level.
func LevelColor(level string) string {
	switch strings.ToLower(level) {
	case "fatal":
		return "\033[1;31m" // bold red
	case "error":
		return "\033[31m" // red
	case "warning":
		return "\033[33m" // yellow
	case "info":
		return "\033[36m" // cyan
	case "debug":
		return "\033[90m" // gray
	default:
		return ""
	}
}

// PriorityColor returns ANSI color for priority.
func PriorityColor(priority string) string {
	switch strings.ToLower(priority) {
	case "critical":
		return "\033[1;31m"
	case "high":
		return "\033[31m"
	case "medium":
		return "\033[33m"
	case "low":
		return "\033[90m"
	default:
		return ""
	}
}

const Reset = "\033[0m"
const Bold = "\033[1m"
const Dim = "\033[2m"

// PrintJSON outputs data as formatted JSON.
func PrintJSON(v interface{}) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

// Table renders a simple table with headers and rows.
type Table struct {
	Headers []string
	Rows    [][]string
	MaxColW []int // max width per column, 0 = auto
}

func (t *Table) Print() {
	if len(t.Rows) == 0 {
		fmt.Println("No results.")
		return
	}

	termWidth := getTermWidth()

	// Calculate column widths
	widths := make([]int, len(t.Headers))
	for i, h := range t.Headers {
		widths[i] = len(h)
	}
	for _, row := range t.Rows {
		for i, cell := range row {
			if i < len(widths) && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	// Apply max widths
	if len(t.MaxColW) > 0 {
		for i, max := range t.MaxColW {
			if i < len(widths) && max > 0 && widths[i] > max {
				widths[i] = max
			}
		}
	}

	// Shrink last column to fit terminal
	totalW := 0
	for i, w := range widths {
		totalW += w
		if i < len(widths)-1 {
			totalW += 3 // separator " | "
		}
	}
	if termWidth > 0 && totalW > termWidth && len(widths) > 0 {
		excess := totalW - termWidth
		last := len(widths) - 1
		if widths[last] > excess+10 {
			widths[last] -= excess
		}
	}

	// Print header
	fmt.Print(Bold)
	for i, h := range t.Headers {
		if i > 0 {
			fmt.Print(Dim, " │ ", Reset, Bold)
		}
		fmt.Printf("%-*s", widths[i], h)
	}
	fmt.Println(Reset)

	// Separator
	for i, w := range widths {
		if i > 0 {
			fmt.Print("─┼─")
		}
		fmt.Print(strings.Repeat("─", w))
	}
	fmt.Println()

	// Rows
	for _, row := range t.Rows {
		for i, cell := range row {
			if i >= len(widths) {
				break
			}
			if i > 0 {
				fmt.Print(Dim, " │ ", Reset)
			}
			display := cell
			if len(display) > widths[i] {
				display = display[:widths[i]-1] + "…"
			}
			fmt.Printf("%-*s", widths[i], display)
		}
		fmt.Println()
	}
}

func getTermWidth() int {
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 120
	}
	return w
}

// TimeAgo formats a timestamp as a human-readable relative time.
func TimeAgo(timestamp string) string {
	t, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		// Try without timezone
		t, err = time.Parse("2006-01-02T15:04:05Z", timestamp)
		if err != nil {
			return timestamp
		}
	}

	d := time.Since(t)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds ago", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	default:
		return t.Format("02 Jan 2006")
	}
}

// Sparkline renders a tiny sparkline from time-series data.
func Sparkline(data [][2]float64) string {
	if len(data) == 0 {
		return ""
	}
	blocks := []rune("▁▂▃▄▅▆▇█")

	// Find max
	max := 0.0
	for _, d := range data {
		if d[1] > max {
			max = d[1]
		}
	}
	if max == 0 {
		return strings.Repeat(string(blocks[0]), min(len(data), 20))
	}

	// Sample down to ~20 chars
	step := 1
	if len(data) > 20 {
		step = len(data) / 20
	}

	var sb strings.Builder
	for i := 0; i < len(data); i += step {
		idx := int(data[i][1] / max * float64(len(blocks)-1))
		if idx >= len(blocks) {
			idx = len(blocks) - 1
		}
		sb.WriteRune(blocks[idx])
	}
	return sb.String()
}
