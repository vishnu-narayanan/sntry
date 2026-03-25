package cmd

import (
	"fmt"
	"strings"

	"github.com/vishnu-narayanan/sntry/internal/output"
	"github.com/spf13/cobra"
)

var trendsCmd = &cobra.Command{
	Use:   "trends",
	Short: "Show issues with increasing error frequency",
	Example: `  sntry trends
  sntry trends --since 24h -p my-project
  sntry trends --limit 5`,
	RunE: func(cmd *cobra.Command, args []string) error {
		since, _ := cmd.Flags().GetString("since")
		limit, _ := cmd.Flags().GetInt("limit")

		if since == "" {
			since = "24h"
		}

		issues, err := client.ListIssues(flagProject, "is:unresolved", "trends", since, limit)
		if err != nil {
			return err
		}

		if outFormat == output.FormatJSON {
			output.PrintJSON(issues)
			return nil
		}

		if len(issues) == 0 {
			fmt.Println("No trending issues found.")
			return nil
		}

		fmt.Printf("%s📈 Trending issues (last %s)%s\n\n", output.Bold, since, output.Reset)

		tbl := &output.Table{
			Headers: []string{"Short ID", "Level", "Events", "Users", "Last Seen", "Title"},
			MaxColW: []int{20, 7, 8, 6, 10, 0},
		}
		for _, i := range issues {
			level := output.LevelColor(i.Level) + strings.ToUpper(i.Level) + output.Reset
			tbl.Rows = append(tbl.Rows, []string{
				i.ShortID,
				level,
				i.Count,
				fmt.Sprintf("%d", i.UserCount),
				output.TimeAgo(i.LastSeen),
				i.Title,
			})
		}
		tbl.Print()
		return nil
	},
}

func init() {
	trendsCmd.Flags().String("since", "24h", "Time range: 1h, 24h, 7d, 14d")
	trendsCmd.Flags().IntP("limit", "l", 10, "Max results")
	rootCmd.AddCommand(trendsCmd)
}
