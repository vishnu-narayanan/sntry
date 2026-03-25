package cmd

import (
	"fmt"
	"os"

	"github.com/vishnu-narayanan/sntry/internal/api"
	"github.com/vishnu-narayanan/sntry/internal/config"
	"github.com/vishnu-narayanan/sntry/internal/output"
	"github.com/spf13/cobra"
)

var (
	flagOrg     string
	flagProject string
	flagFormat  string
	client      *api.Client
	outFormat   output.Format
)

var rootCmd = &cobra.Command{
	Use:   "sntry",
	Short: "Sentry incident triage CLI",
	Long:  `sntry is a fast incident triage CLI for Sentry. It reads auth from ~/.sentryclirc and SENTRY_AUTH_TOKEN.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Skip client init for help/completion
		if cmd.Name() == "help" || cmd.Name() == "completion" || cmd.Name() == "version" {
			return nil
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}
		client = api.NewClient(cfg, flagOrg)

		if client.Org == "" {
			return fmt.Errorf("org is required. Set --org, SENTRY_ORG, or [defaults] org in ~/.sentryclirc")
		}

		switch flagFormat {
		case "json":
			outFormat = output.FormatJSON
		case "compact":
			outFormat = output.FormatCompact
		default:
			outFormat = output.FormatTable
		}

		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&flagOrg, "org", "o", "", "Sentry organization slug")
	rootCmd.PersistentFlags().StringVarP(&flagProject, "project", "p", "", "Sentry project slug")
	rootCmd.PersistentFlags().StringVarP(&flagFormat, "format", "f", "table", "Output format: table, json, compact")

	rootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("sntry v0.1.0")
	},
}
