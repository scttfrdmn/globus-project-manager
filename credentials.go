package main

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

func credentialsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "credentials",
		Short:   "Manage secret keys (credentials)",
		Aliases: []string{"creds"},
	}
	cmd.AddCommand(credentialsListCmd())
	cmd.AddCommand(credentialsCreateCmd())
	cmd.AddCommand(credentialsDeleteCmd())
	cmd.AddCommand(credentialsRotateCmd())
	cmd.AddCommand(credentialsListAgeCmd())
	cmd.AddCommand(credentialsProcessDeletionsCmd())
	return cmd
}

func credentialsListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list CLIENT_ID",
		Short: "List secret keys for a service account",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAuth(); err != nil {
				return err
			}
			ctx := context.Background()
			creds, err := api.getCredentials(ctx, args[0])
			if err != nil {
				return fmt.Errorf("list credentials: %w", err)
			}

			if outputFmt == "json" || outputFmt == "yaml" {
				return printOutput(creds)
			}

			if len(creds) == 0 {
				printWarn("No credentials found.")
				return nil
			}

			headers := []string{"ID", "Name", "Created"}
			rows := make([][]string, 0, len(creds))
			for _, c := range creds {
				rows = append(rows, []string{c.ID, truncate(c.Name, 40), fmtTime(c.Created)})
			}
			printTable(headers, rows)
			return nil
		},
	}
}

func credentialsCreateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "create CLIENT_ID NAME",
		Short: "Create a new secret key for a service account",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAuth(); err != nil {
				return err
			}
			clientID, name := args[0], args[1]
			ctx := context.Background()
			cred, err := api.createCredential(ctx, clientID, name)
			if err != nil {
				return fmt.Errorf("create credential: %w", err)
			}
			storeCredMeta(clientID, cred)

			if outputFmt == "json" || outputFmt == "yaml" {
				return printOutput(cred)
			}
			printSuccess(fmt.Sprintf("Created credential: %s", bold.Sprint(cred.Name)))
			fmt.Printf("  ID:     %s\n", cred.ID)
			boldYellow.Printf("  Secret: %s\n", cred.Secret)
			boldRed.Printf("  ⚠  This is the only time the secret will be displayed. Save it now.\n")
			return nil
		},
	}
}

func credentialsDeleteCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "delete CLIENT_ID CREDENTIAL_ID",
		Short: "Delete a secret key",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAuth(); err != nil {
				return err
			}
			clientID, credID := args[0], args[1]
			if !force {
				boldYellow.Printf("Delete credential %s? This cannot be undone. Use --force to confirm.\n", credID)
				return nil
			}
			ctx := context.Background()
			if err := api.deleteCredential(ctx, clientID, credID); err != nil {
				return fmt.Errorf("delete credential: %w", err)
			}
			removeCredMeta(credID)
			printSuccess(fmt.Sprintf("Deleted credential %s.", credID))
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "skip confirmation")
	return cmd
}

func credentialsRotateCmd() *cobra.Command {
	var (
		name           string
		transitionDays int
	)
	cmd := &cobra.Command{
		Use:   "rotate CLIENT_ID CREDENTIAL_ID",
		Short: "Rotate a secret key (create new, schedule old for deletion)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAuth(); err != nil {
				return err
			}
			clientID, oldCredID := args[0], args[1]
			ctx := context.Background()

			// Find old credential
			creds, err := api.getCredentials(ctx, clientID)
			if err != nil {
				return fmt.Errorf("list credentials: %w", err)
			}
			var oldCred *Credential
			for i := range creds {
				if creds[i].ID == oldCredID {
					oldCred = &creds[i]
					break
				}
			}
			if oldCred == nil {
				return fmt.Errorf("credential %s not found for client %s", oldCredID, clientID)
			}

			newName := name
			if newName == "" {
				newName = fmt.Sprintf("Rotated from %s", oldCred.Name)
			}

			// Create new credential
			newCred, err := api.createCredential(ctx, clientID, newName)
			if err != nil {
				return fmt.Errorf("create new credential: %w", err)
			}
			storeCredMeta(clientID, newCred)

			// Update rotation metadata
			if m := getCredMeta(oldCredID); m != nil {
				m.RotatedTo = newCred.ID
				if transitionDays > 0 {
					m.ScheduledDeletion = time.Now().Add(time.Duration(transitionDays) * 24 * time.Hour).UTC().Format(time.RFC3339)
				}
				_ = saveConfig()
			}
			if m := getCredMeta(newCred.ID); m != nil {
				m.RotatedFrom = oldCredID
				_ = saveConfig()
			}

			if outputFmt == "json" || outputFmt == "yaml" {
				return printOutput(newCred)
			}
			printSuccess("Rotation complete.")
			fmt.Printf("  New credential: %s\n", bold.Sprint(newCred.Name))
			fmt.Printf("  ID:     %s\n", newCred.ID)
			boldYellow.Printf("  Secret: %s\n", newCred.Secret)
			boldRed.Printf("  ⚠  Save this secret now — it will not be shown again.\n")
			if transitionDays > 0 {
				del := time.Now().Add(time.Duration(transitionDays) * 24 * time.Hour).Format("2006-01-02")
				boldYellow.Printf("\n  Old credential %s is scheduled for deletion on %s.\n", oldCredID, del)
				fmt.Printf("  Run 'globus-pm credentials process-deletions' when ready.\n")
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&name, "name", "n", "", "name for new credential (default: 'Rotated from <old>')")
	cmd.Flags().IntVarP(&transitionDays, "transition-days", "t", 7, "days before old credential is eligible for deletion (0 to skip scheduling)")
	return cmd
}

func credentialsListAgeCmd() *cobra.Command {
	var ageWarning int
	cmd := &cobra.Command{
		Use:   "list-age CLIENT_ID",
		Short: "Show credential ages (uses locally tracked creation dates)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAuth(); err != nil {
				return err
			}
			ctx := context.Background()
			creds, err := api.getCredentials(ctx, args[0])
			if err != nil {
				return fmt.Errorf("list credentials: %w", err)
			}
			if len(creds) == 0 {
				printWarn("No credentials found.")
				return nil
			}

			type row struct {
				ID           string
				Name         string
				AgeDays      string
				Status       string
				ScheduledDel string
			}
			var rows []row
			for _, c := range creds {
				age, ok := credAgedays(c.ID)
				ageStr := "unknown"
				if ok {
					ageStr = fmt.Sprintf("%d", age)
					if age >= ageWarning {
						ageStr = boldRed.Sprintf("%d ⚠", age)
					}
				}
				status := "active"
				schedDel := ""
				if m := getCredMeta(c.ID); m != nil {
					if m.RotatedTo != "" {
						status = "rotated out"
					}
					if m.ScheduledDeletion != "" {
						schedDel = fmtTime(m.ScheduledDeletion)
						status = "pending deletion"
					}
				}
				rows = append(rows, row{c.ID, truncate(c.Name, 36), ageStr, status, schedDel})
			}

			if outputFmt == "json" || outputFmt == "yaml" {
				return printOutput(rows)
			}

			headers := []string{"ID", "Name", "Age (days)", "Status", "Scheduled Deletion"}
			tableRows := make([][]string, 0, len(rows))
			for _, r := range rows {
				tableRows = append(tableRows, []string{r.ID, r.Name, r.AgeDays, r.Status, r.ScheduledDel})
			}
			printTable(headers, tableRows)
			return nil
		},
	}
	cmd.Flags().IntVarP(&ageWarning, "age-warning", "a", 90, "highlight credentials older than N days")
	return cmd
}

func credentialsProcessDeletionsCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "process-deletions",
		Short: "Delete credentials that have passed their scheduled deletion date",
		RunE: func(cmd *cobra.Command, args []string) error {
			if cfg.CredMeta == nil {
				fmt.Println("No credential metadata found. Nothing to process.")
				return nil
			}

			now := time.Now().UTC()
			type pending struct {
				credID   string
				clientID string
				name     string
				dueDate  string
			}
			var toDelete []pending
			for credID, m := range cfg.CredMeta {
				if m.ScheduledDeletion == "" {
					continue
				}
				t, err := time.Parse(time.RFC3339, m.ScheduledDeletion)
				if err != nil {
					continue
				}
				if t.Before(now) {
					toDelete = append(toDelete, pending{credID, m.ClientID, m.Name, fmtTime(m.ScheduledDeletion)})
				}
			}

			if len(toDelete) == 0 {
				fmt.Println("No credentials due for deletion.")
				return nil
			}

			fmt.Printf("%d credential(s) due for deletion:\n\n", len(toDelete))
			for i, p := range toDelete {
				fmt.Printf("  %d. %s (%s) — due %s\n", i+1, p.name, p.credID, p.dueDate)
			}

			if !force {
				boldYellow.Printf("\nUse --force to proceed with deletion.\n")
				return nil
			}

			if err := requireAuth(); err != nil {
				return err
			}
			ctx := context.Background()
			ok, fail := 0, 0
			for _, p := range toDelete {
				if err := api.deleteCredential(ctx, p.clientID, p.credID); err != nil {
					boldRed.Printf("  ✗ %s: %v\n", p.credID, err)
					fail++
				} else {
					removeCredMeta(p.credID)
					boldGreen.Printf("  ✓ %s deleted\n", p.credID)
					ok++
				}
			}
			fmt.Printf("\nDeleted %d, failed %d.\n", ok, fail)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "actually perform the deletions")
	return cmd
}

