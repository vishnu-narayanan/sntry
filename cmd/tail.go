package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/vishnu-narayanan/sntry/internal/output"
	"github.com/spf13/cobra"
)

var tailCmd = &cobra.Command{
	Use:   "tail",
	Short: "Live-tail errors from a project (polls for new issues)",
	Example: `  sntry tail -p my-project
  sntry tail -p my-project --poll 10s --query "level:error"
  sntry tail -p external-karzoun --poll 5s`,
	RunE: func(cmd *cobra.Command, args []string) error {
		query, _ := cmd.Flags().GetString("query")
		pollStr, _ := cmd.Flags().GetString("poll")

		poll, err := time.ParseDuration(pollStr)
		if err != nil {
			return fmt.Errorf("invalid --poll value: %w", err)
		}

		if query == "" {
			query = "is:unresolved"
		}

		fmt.Printf("%sTailing %s (poll: %s, query: %s) — Ctrl+C to stop%s\n\n",
			output.Bold, flagProject, poll, query, output.Reset)

		seen := make(map[string]bool)
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

		// Initial fetch to populate seen set
		issues, err := client.ListIssues(flagProject, query, "date", "1h", 25)
		if err != nil {
			return err
		}
		for _, i := range issues {
			seen[i.ID] = true
		}
		fmt.Printf("%s(loaded %d existing issues, watching for new activity...)%s\n",
			output.Dim, len(issues), output.Reset)

		ticker := time.NewTicker(poll)
		defer ticker.Stop()

		for {
			select {
			case <-sig:
				fmt.Println("\nStopped.")
				return nil
			case <-ticker.C:
				issues, err := client.ListIssues(flagProject, query, "date", "1h", 25)
				if err != nil {
					fmt.Fprintf(os.Stderr, "poll error: %v\n", err)
					continue
				}
				for _, i := range issues {
					if !seen[i.ID] {
						seen[i.ID] = true
						levelC := output.LevelColor(i.Level)
						now := time.Now().Format("15:04:05")
						fmt.Printf("%s%s%s %s%-5s%s %s %s(%s)%s\n",
							output.Dim, now, output.Reset,
							levelC, strings.ToUpper(i.Level), output.Reset,
							truncate(i.Title, 80),
							output.Dim, i.ShortID, output.Reset)
					}
				}
			}
		}
	},
}

func init() {
	tailCmd.Flags().String("poll", "10s", "Poll interval")
	tailCmd.Flags().StringP("query", "q", "", "Sentry search query")
	rootCmd.AddCommand(tailCmd)
}
