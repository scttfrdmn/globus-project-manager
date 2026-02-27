package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func projectsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "projects",
		Short: "Manage Globus projects",
	}
	cmd.AddCommand(projectsListCmd())
	cmd.AddCommand(projectsCreateCmd())
	return cmd
}

func projectsListCmd() *cobra.Command {
	var (
		search      string
		filterName  string
		filterEmail string
		filterID    string
	)
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List Globus projects",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAuth(); err != nil {
				return err
			}
			ctx := context.Background()
			projects, err := api.getProjects(ctx)
			if err != nil {
				return fmt.Errorf("list projects: %w", err)
			}

			// Client-side filtering
			var filtered []Project
			for _, p := range projects {
				if search != "" {
					q := strings.ToLower(search)
					if !strings.Contains(strings.ToLower(p.DisplayName), q) &&
						!strings.Contains(strings.ToLower(p.Description), q) {
						continue
					}
				}
				if filterName != "" && !strings.Contains(strings.ToLower(p.DisplayName), strings.ToLower(filterName)) {
					continue
				}
				if filterEmail != "" && !strings.Contains(strings.ToLower(p.ContactEmail), strings.ToLower(filterEmail)) {
					continue
				}
				if filterID != "" && p.ID != filterID {
					continue
				}
				filtered = append(filtered, p)
			}

			if outputFmt == "json" || outputFmt == "yaml" {
				return printOutput(filtered)
			}

			if len(filtered) == 0 {
				printWarn("No projects found.")
				return nil
			}

			headers := []string{"ID", "Name", "Contact Email", "Created"}
			rows := make([][]string, 0, len(filtered))
			for _, p := range filtered {
				rows = append(rows, []string{p.ID, truncate(p.DisplayName, 40), p.ContactEmail, fmtTime(p.CreatedAt)})
			}
			printTable(headers, rows)
			dimGray.Printf("\n%d project(s)\n", len(filtered))
			return nil
		},
	}
	cmd.Flags().StringVarP(&search, "search", "s", "", "search project names and descriptions")
	cmd.Flags().StringVarP(&filterName, "name", "n", "", "filter by name (partial match)")
	cmd.Flags().StringVarP(&filterEmail, "email", "e", "", "filter by contact email (partial match)")
	cmd.Flags().StringVar(&filterID, "id", "", "filter by exact project ID")
	return cmd
}

func projectsCreateCmd() *cobra.Command {
	var email string
	cmd := &cobra.Command{
		Use:   "create NAME",
		Short: "Create a new Globus project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAuth(); err != nil {
				return err
			}
			name := args[0]
			if len(strings.TrimSpace(name)) < 3 {
				return fmt.Errorf("project name must be at least 3 characters")
			}
			ctx := context.Background()
			project, err := api.createProject(ctx, name, email)
			if err != nil {
				return fmt.Errorf("create project: %w", err)
			}
			if outputFmt == "json" || outputFmt == "yaml" {
				return printOutput(project)
			}
			printSuccess(fmt.Sprintf("Created project: %s", bold.Sprint(project.DisplayName)))
			fmt.Printf("  ID:    %s\n", project.ID)
			fmt.Printf("  Email: %s\n", project.ContactEmail)
			return nil
		},
	}
	cmd.Flags().StringVarP(&email, "email", "e", "", "contact email (required)")
	_ = cmd.MarkFlagRequired("email")
	return cmd
}
