package main

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

func adminCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "admin",
		Short: "Manage project administrators",
	}
	cmd.AddCommand(adminListCmd())
	cmd.AddCommand(adminAddCmd())
	cmd.AddCommand(adminRemoveCmd())
	return cmd
}

func adminListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list PROJECT_ID",
		Short: "List administrators of a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAuth(); err != nil {
				return err
			}
			ctx := context.Background()
			project, err := api.getProject(ctx, args[0])
			if err != nil {
				return fmt.Errorf("get project: %w", err)
			}

			if outputFmt == "json" || outputFmt == "yaml" {
				return printOutput(project.AdminIDs)
			}

			if len(project.AdminIDs) == 0 {
				printWarn("No admins found.")
				return nil
			}

			// Look up identities for human-readable output
			headers := []string{"#", "ID", "Username"}
			rows := make([][]string, 0, len(project.AdminIDs))
			for i, id := range project.AdminIDs {
				username := "unknown"
				if idents, err := api.getIdentitiesByID(ctx, id); err == nil && len(idents) > 0 {
					username = idents[0].Username
				}
				rows = append(rows, []string{fmt.Sprintf("%d", i+1), id, username})
			}
			fmt.Printf("Admins for project %s:\n\n", args[0])
			printTable(headers, rows)
			return nil
		},
	}
}

func adminAddCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "add PROJECT_ID USERNAME",
		Short: "Add an administrator to a project (by Globus username)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAuth(); err != nil {
				return err
			}
			projectID, username := args[0], args[1]
			ctx := context.Background()

			// Resolve username to identity ID
			idents, err := api.getIdentitiesByUsername(ctx, username)
			if err != nil {
				return fmt.Errorf("lookup identity: %w", err)
			}
			if len(idents) == 0 {
				return fmt.Errorf("identity %q not found", username)
			}
			identityID := idents[0].ID

			if _, err := api.updateProject(ctx, projectID, []string{identityID}, nil); err != nil {
				return fmt.Errorf("add admin: %w", err)
			}
			printSuccess(fmt.Sprintf("Added %s (%s) as admin.", username, identityID))
			return nil
		},
	}
}

func adminRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove PROJECT_ID IDENTITY_ID",
		Short: "Remove an administrator from a project (by identity ID)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAuth(); err != nil {
				return err
			}
			projectID, identityID := args[0], args[1]
			ctx := context.Background()

			// Safety: don't remove the last admin
			project, err := api.getProject(ctx, projectID)
			if err != nil {
				return fmt.Errorf("get project: %w", err)
			}
			if len(project.AdminIDs) <= 1 {
				return fmt.Errorf("cannot remove the last admin from a project")
			}

			if _, err := api.updateProject(ctx, projectID, nil, []string{identityID}); err != nil {
				return fmt.Errorf("remove admin: %w", err)
			}
			printSuccess(fmt.Sprintf("Removed admin %s.", identityID))
			return nil
		},
	}
}
