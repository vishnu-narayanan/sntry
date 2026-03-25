package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/vishnu-narayanan/sntry/internal/output"
	"github.com/spf13/cobra"
)

var issuesCmd = &cobra.Command{
	Use:   "issues",
	Short: "Query and inspect issues",
}

var issuesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List issues with sorting and filtering",
	Example: `  sntry issues list --since 1h --sort freq
  sntry issues list --query "is:unresolved level:error" --sort trends
  sntry issues list -p my-project --query "PG::QueryCanceled"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		query, _ := cmd.Flags().GetString("query")
		sort, _ := cmd.Flags().GetString("sort")
		since, _ := cmd.Flags().GetString("since")
		limit, _ := cmd.Flags().GetInt("limit")

		if query == "" {
			query = "is:unresolved"
		}

		issues, err := client.ListIssues(flagProject, query, sort, since, limit)
		if err != nil {
			return err
		}

		if outFormat == output.FormatJSON {
			output.PrintJSON(issues)
			return nil
		}

		if outFormat == output.FormatCompact {
			for _, i := range issues {
				level := output.LevelColor(i.Level) + strings.ToUpper(i.Level[:1]) + output.Reset
				fmt.Printf("%s %s %sx %s\n", level, i.ShortID, i.Count, truncate(i.Title, 80))
			}
			return nil
		}

		tbl := &output.Table{
			Headers: []string{"Short ID", "Level", "Count", "Users", "Last Seen", "Priority", "Title"},
			MaxColW: []int{20, 7, 8, 6, 10, 8, 0},
		}
		for _, i := range issues {
			level := output.LevelColor(i.Level) + i.Level + output.Reset
			priority := output.PriorityColor(i.Priority) + i.Priority + output.Reset
			tbl.Rows = append(tbl.Rows, []string{
				i.ShortID,
				level,
				i.Count,
				fmt.Sprintf("%d", i.UserCount),
				output.TimeAgo(i.LastSeen),
				priority,
				i.Title,
			})
		}
		tbl.Print()
		return nil
	},
}

var issuesShowCmd = &cobra.Command{
	Use:   "show <issue-id>",
	Short: "Show detailed info for an issue",
	Args:  cobra.ExactArgs(1),
	Example: `  sntry issues show 6841145901
  sntry issues show MYAPP-A8Q`,
	RunE: func(cmd *cobra.Command, args []string) error {
		issue, err := client.GetIssue(args[0])
		if err != nil {
			return err
		}

		if outFormat == output.FormatJSON {
			output.PrintJSON(issue)
			return nil
		}

		// Header
		levelC := output.LevelColor(issue.Level)
		priorityC := output.PriorityColor(issue.Priority)
		fmt.Printf("%s%s %s%s\n", output.Bold, issue.ShortID, issue.Title, output.Reset)
		fmt.Println(strings.Repeat("─", 60))

		fmt.Printf("  Level:      %s%s%s\n", levelC, issue.Level, output.Reset)
		fmt.Printf("  Priority:   %s%s%s\n", priorityC, issue.Priority, output.Reset)
		fmt.Printf("  Status:     %s (%s)\n", issue.Status, issue.Substatus)
		fmt.Printf("  Count:      %s events\n", issue.Count)
		fmt.Printf("  Users:      %d\n", issue.UserCount)
		fmt.Printf("  Unhandled:  %v\n", issue.IsUnhandled)
		fmt.Printf("  First seen: %s (%s)\n", issue.FirstSeen, output.TimeAgo(issue.FirstSeen))
		fmt.Printf("  Last seen:  %s (%s)\n", issue.LastSeen, output.TimeAgo(issue.LastSeen))
		fmt.Printf("  Culprit:    %s\n", issue.Culprit)
		fmt.Printf("  Project:    %s\n", issue.Project.Name)
		fmt.Printf("  Link:       %s\n", issue.Permalink)

		if issue.FirstRelease != nil {
			fmt.Printf("  1st release: %s\n", issue.FirstRelease.ShortVersion)
		}
		if issue.LastRelease != nil {
			fmt.Printf("  Last release: %s\n", issue.LastRelease.ShortVersion)
		}

		// Sparkline from stats
		if stats, ok := issue.Stats["24h"]; ok && len(stats) > 0 {
			fmt.Printf("\n  24h trend:  %s\n", output.Sparkline(stats))
		}

		// Assignee
		if issue.AssignedTo != nil && string(issue.AssignedTo) != "null" {
			var assignee map[string]interface{}
			if json.Unmarshal(issue.AssignedTo, &assignee) == nil {
				if name, ok := assignee["name"].(string); ok {
					fmt.Printf("  Assigned:   %s\n", name)
				}
			}
		}

		return nil
	},
}

var issuesTagsCmd = &cobra.Command{
	Use:   "tags <issue-id> [tag-key]",
	Short: "Show tag distribution for an issue",
	Args:  cobra.RangeArgs(1, 2),
	Example: `  sntry issues tags 6841145901
  sntry issues tags 6841145901 transaction
  sntry issues tags MYAPP-A8Q environment`,
	RunE: func(cmd *cobra.Command, args []string) error {
		issueID := args[0]

		if len(args) == 2 {
			// Show specific tag values
			tag, err := client.GetIssueTagValues(issueID, args[1])
			if err != nil {
				return err
			}

			if outFormat == output.FormatJSON {
				output.PrintJSON(tag)
				return nil
			}

			fmt.Printf("%sTag: %s%s  (unique: %d, total: %d)\n\n",
				output.Bold, tag.Key, output.Reset, tag.UniqueValues, tag.TotalValues)

			tbl := &output.Table{
				Headers: []string{"Count", "%", "Value", "Last Seen"},
				MaxColW: []int{8, 6, 0, 10},
			}
			for _, v := range tag.TopValues {
				pct := float64(v.Count) / float64(tag.TotalValues) * 100
				tbl.Rows = append(tbl.Rows, []string{
					fmt.Sprintf("%d", v.Count),
					fmt.Sprintf("%.1f%%", pct),
					v.Value,
					output.TimeAgo(v.LastSeen),
				})
			}
			tbl.Print()
			return nil
		}

		// Show all tags summary
		tags, err := client.GetIssueTags(issueID)
		if err != nil {
			return err
		}

		if outFormat == output.FormatJSON {
			output.PrintJSON(tags)
			return nil
		}

		tbl := &output.Table{
			Headers: []string{"Tag", "Unique Values", "Total"},
		}
		for _, t := range tags {
			tbl.Rows = append(tbl.Rows, []string{
				t.Key,
				fmt.Sprintf("%d", t.UniqueValues),
				fmt.Sprintf("%d", t.TotalValues),
			})
		}
		tbl.Print()
		return nil
	},
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}

func init() {
	issuesListCmd.Flags().StringP("query", "q", "", "Sentry search query (default: is:unresolved)")
	issuesListCmd.Flags().StringP("sort", "s", "date", "Sort: date, freq, trends, new, user")
	issuesListCmd.Flags().String("since", "", "Time range: 1h, 24h, 7d, 14d")
	issuesListCmd.Flags().IntP("limit", "l", 20, "Max results (max 100)")

	issuesCmd.AddCommand(issuesListCmd)
	issuesCmd.AddCommand(issuesShowCmd)
	issuesCmd.AddCommand(issuesTagsCmd)
	rootCmd.AddCommand(issuesCmd)
}
