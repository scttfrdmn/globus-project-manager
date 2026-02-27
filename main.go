package main

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	cfgFile   string
	outputFmt string
	noColor   bool
	api       *authAPI
)

var rootCmd = &cobra.Command{
	Use:   "globus-pm",
	Short: "Manage Globus projects, service accounts, and credentials",
	Long: `globus-pm manages Globus Auth API v2 resources:
  projects    — create and list Globus projects
  clients     — manage service accounts within a project
  credentials — manage secret keys for service accounts
  admin       — manage project administrators`,
	SilenceUsage: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if noColor {
			color.NoColor = true
		}
		return nil
	},
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default ~/.config/globus-pm/config.json)")
	rootCmd.PersistentFlags().StringVarP(&outputFmt, "format", "f", "table", "output format: table, json, yaml")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "disable color output")

	rootCmd.AddCommand(projectsCmd())
	rootCmd.AddCommand(clientsCmd())
	rootCmd.AddCommand(credentialsCmd())
	rootCmd.AddCommand(adminCmd())
	rootCmd.AddCommand(whoamiCmd())
	rootCmd.AddCommand(loginCmd())
}

func requireAuth() error {
	if api != nil {
		return nil
	}
	var err error
	api, err = initAuth()
	return err
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
