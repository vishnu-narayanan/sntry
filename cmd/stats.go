package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/vishnu-narayanan/sntry/internal/output"
	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show error rate timeline for a project",
	Example: `  sntry stats -p my-project --since 1h --resolution 5m
  sntry stats -p my-project --since 24h
  sntry stats -p external-karzoun --since 6h`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagProject == "" {
			return fmt.Errorf("--project is required for stats")
		}

		since, _ := cmd.Flags().GetString("since")
		resolution, _ := cmd.Flags().GetString("resolution")

		sinceTime, err := parseDuration(since)
		if err != nil {
			return fmt.Errorf("invalid --since value: %w", err)
		}

		sinceUnix := time.Now().Add(-sinceTime).Unix()

		stats, err := client.GetProjectStats(flagProject, "received", resolution, sinceUnix, 0)
		if err != nil {
			return err
		}

		if outFormat == output.FormatJSON {
			output.PrintJSON(stats)
			return nil
		}

		if len(stats) == 0 {
			fmt.Println("No data.")
			return nil
		}

		fmt.Printf("%sError rate: %s (last %s, resolution %s)%s\n\n",
			output.Bold, flagProject, since, resolution, output.Reset)

		// Find max for scaling
		maxVal := int64(0)
		total := int64(0)
		for _, s := range stats {
			if s[1] > maxVal {
				maxVal = s[1]
			}
			total += s[1]
		}

		// Render bar chart
		barWidth := 40
		for _, s := range stats {
			t := time.Unix(s[0], 0)
			count := s[1]
			bar := ""
			if maxVal > 0 {
				w := int(float64(count) / float64(maxVal) * float64(barWidth))
				if count > 0 && w == 0 {
					w = 1
				}
				color := "\033[32m" // green
				if maxVal > 0 {
					ratio := float64(count) / float64(maxVal)
					if ratio > 0.8 {
						color = "\033[31m" // red
					} else if ratio > 0.5 {
						color = "\033[33m" // yellow
					}
				}
				bar = color + strings.Repeat("█", w) + output.Reset
			}
			fmt.Printf("  %s  %5d  %s\n", t.Format("15:04"), count, bar)
		}
		fmt.Printf("\n  Total: %d events\n", total)
		return nil
	},
}

func parseDuration(s string) (time.Duration, error) {
	if s == "" {
		return time.Hour, nil
	}
	// Support shorthand: 1h, 24h, 7d, 14d, 30m
	if strings.HasSuffix(s, "d") {
		s = s[:len(s)-1]
		var days int
		if _, err := fmt.Sscanf(s, "%d", &days); err != nil {
			return 0, err
		}
		return time.Duration(days) * 24 * time.Hour, nil
	}
	return time.ParseDuration(s)
}

func init() {
	statsCmd.Flags().String("since", "1h", "Time range: 30m, 1h, 6h, 24h, 7d")
	statsCmd.Flags().String("resolution", "1h", "Bucket size: 10s, 1h, 1d")
	rootCmd.AddCommand(statsCmd)
}
