package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/vishnu-narayanan/sntry/internal/api"
	"github.com/vishnu-narayanan/sntry/internal/output"
	"github.com/spf13/cobra"
)

var eventsCmd = &cobra.Command{
	Use:   "events",
	Short: "View event details and stacktraces",
}

var eventsLatestCmd = &cobra.Command{
	Use:   "latest <issue-id>",
	Short: "Show the latest event for an issue with full stacktrace",
	Args:  cobra.ExactArgs(1),
	Example: `  sntry events latest 6841145901
  sntry events latest MYAPP-A8Q`,
	RunE: func(cmd *cobra.Command, args []string) error {
		event, err := client.GetLatestEvent(args[0])
		if err != nil {
			return err
		}

		if outFormat == output.FormatJSON {
			output.PrintJSON(event)
			return nil
		}

		printEvent(event)
		return nil
	},
}

var eventsShowCmd = &cobra.Command{
	Use:   "show <event-id>",
	Short: "Show a specific event by ID",
	Args:  cobra.ExactArgs(1),
	Example: `  sntry events show e6b7a873-7559-45eb-aa76-6e3dd0a4fb6e -p my-project`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagProject == "" {
			return fmt.Errorf("--project is required for events show")
		}
		event, err := client.GetEvent(flagProject, args[0])
		if err != nil {
			return err
		}

		if outFormat == output.FormatJSON {
			output.PrintJSON(event)
			return nil
		}

		printEvent(event)
		return nil
	},
}

var eventsListCmd = &cobra.Command{
	Use:   "list <issue-id>",
	Short: "List recent events for an issue",
	Args:  cobra.ExactArgs(1),
	Example: `  sntry events list 6841145901 --limit 10`,
	RunE: func(cmd *cobra.Command, args []string) error {
		limit, _ := cmd.Flags().GetInt("limit")
		events, err := client.ListIssueEvents(args[0], limit)
		if err != nil {
			return err
		}

		if outFormat == output.FormatJSON {
			output.PrintJSON(events)
			return nil
		}

		tbl := &output.Table{
			Headers: []string{"Event ID", "Date", "Tags"},
			MaxColW: []int{36, 10, 0},
		}
		for _, e := range events {
			tagStrs := []string{}
			for _, t := range e.Tags {
				if t.Key == "environment" || t.Key == "server_name" || t.Key == "transaction" {
					tagStrs = append(tagStrs, t.Key+"="+t.Value)
				}
			}
			tbl.Rows = append(tbl.Rows, []string{
				e.EventID,
				output.TimeAgo(e.DateCreated),
				strings.Join(tagStrs, ", "),
			})
		}
		tbl.Print()
		return nil
	},
}

func printEvent(event *api.Event) {
	fmt.Printf("%s%s%s\n", output.Bold, event.Title, output.Reset)
	fmt.Println(strings.Repeat("─", 60))
	fmt.Printf("  Event:  %s\n", event.EventID)
	fmt.Printf("  Date:   %s (%s)\n", event.DateCreated, output.TimeAgo(event.DateCreated))

	if event.User != nil {
		parts := []string{}
		if event.User.Email != "" {
			parts = append(parts, event.User.Email)
		}
		if event.User.IP != "" {
			parts = append(parts, event.User.IP)
		}
		if len(parts) > 0 {
			fmt.Printf("  User:   %s\n", strings.Join(parts, " | "))
		}
	}

	// Tags
	if len(event.Tags) > 0 {
		fmt.Printf("\n  %sTags:%s\n", output.Bold, output.Reset)
		for _, t := range event.Tags {
			fmt.Printf("    %s%s%s = %s\n", output.Dim, t.Key, output.Reset, t.Value)
		}
	}

	// Exception entries
	for _, entry := range event.Entries {
		switch entry.Type {
		case "exception":
			var excData api.ExceptionData
			if err := json.Unmarshal(entry.Data, &excData); err != nil {
				continue
			}
			for _, exc := range excData.Values {
				fmt.Printf("\n  %s%sException: %s%s\n", output.Bold, output.LevelColor("error"), exc.Type, output.Reset)
				fmt.Printf("  %s\n", exc.Value)

				if exc.Mechanism != nil {
					handled := "unhandled"
					if exc.Mechanism.Handled {
						handled = "handled"
					}
					fmt.Printf("  Mechanism: %s (%s)\n", exc.Mechanism.Type, handled)
				}

				if exc.Stacktrace != nil && len(exc.Stacktrace.Frames) > 0 {
					fmt.Printf("\n  %sStacktrace (most recent last):%s\n", output.Bold, output.Reset)
					frames := exc.Stacktrace.Frames
					// Show last 15 frames
					start := 0
					if len(frames) > 15 {
						start = len(frames) - 15
						fmt.Printf("  %s... %d more frames ...%s\n", output.Dim, start, output.Reset)
					}
					for _, f := range frames[start:] {
						marker := " "
						color := output.Dim
						if f.InApp {
							marker = ">"
							color = ""
						}
						lineInfo := ""
						if f.LineNo > 0 {
							lineInfo = fmt.Sprintf(":%d", f.LineNo)
						}
						fmt.Printf("  %s%s %s%s%s in %s%s\n",
							color, marker, f.Filename, lineInfo, output.Reset, f.Function, output.Reset)
					}
				}
			}

		case "breadcrumbs":
			showBreadcrumbs, _ := json.Marshal(entry.Data)
			var bcData api.BreadcrumbData
			if err := json.Unmarshal(showBreadcrumbs, &bcData); err != nil {
				continue
			}
			if len(bcData.Values) > 0 {
				fmt.Printf("\n  %sBreadcrumbs (last 10):%s\n", output.Bold, output.Reset)
				start := 0
				if len(bcData.Values) > 10 {
					start = len(bcData.Values) - 10
				}
				for _, bc := range bcData.Values[start:] {
					levelC := output.LevelColor(bc.Level)
					cat := bc.Category
					if cat == "" {
						cat = bc.Type
					}
					msg := bc.Message
					if msg == "" {
						if d, ok := bc.Data["url"]; ok {
							msg = fmt.Sprintf("%v", d)
						}
					}
					fmt.Printf("    %s%-8s%s %-12s %s\n",
						levelC, bc.Level, output.Reset, cat, truncate(msg, 60))
				}
			}
		}
	}
	fmt.Println()
}

func init() {
	eventsListCmd.Flags().IntP("limit", "l", 10, "Max events to show")

	eventsCmd.AddCommand(eventsLatestCmd)
	eventsCmd.AddCommand(eventsShowCmd)
	eventsCmd.AddCommand(eventsListCmd)
	rootCmd.AddCommand(eventsCmd)
}
