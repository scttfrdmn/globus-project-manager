package main

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

func whoamiCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show the currently authenticated Globus identity",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAuth(); err != nil {
				return err
			}
			ctx := context.Background()
			u, err := api.getUserInfo(ctx)
			if err != nil {
				return fmt.Errorf("get user info: %w", err)
			}
			if outputFmt == "json" || outputFmt == "yaml" {
				return printOutput(u)
			}
			boldCyan.Printf("Authenticated as:\n")
			fmt.Printf("  Username: %s\n", u.Username)
			fmt.Printf("  Name:     %s\n", u.Name)
			fmt.Printf("  Email:    %s\n", u.Email)
			fmt.Printf("  ID:       %s\n", u.Sub)
			return nil
		},
	}
}
