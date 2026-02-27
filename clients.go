package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

func clientsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clients",
		Short: "Manage service accounts (clients)",
	}
	cmd.AddCommand(clientsListCmd())
	cmd.AddCommand(clientsCreateCmd())
	cmd.AddCommand(clientsUpdateRedirectURIsCmd())
	cmd.AddCommand(clientsUpdateMetadataCmd())
	return cmd
}

func clientsListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list PROJECT_ID",
		Short: "List service accounts in a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAuth(); err != nil {
				return err
			}
			projectID := args[0]
			ctx := context.Background()
			all, err := api.getClients(ctx)
			if err != nil {
				return fmt.Errorf("list clients: %w", err)
			}
			var clients []GlobusClient
			for _, c := range all {
				if c.ProjectID == projectID {
					clients = append(clients, c)
				}
			}

			if outputFmt == "json" || outputFmt == "yaml" {
				return printOutput(clients)
			}

			if len(clients) == 0 {
				printWarn("No service accounts found in this project.")
				return nil
			}

			headers := []string{"ID", "Name", "Type", "Visibility"}
			rows := make([][]string, 0, len(clients))
			for _, c := range clients {
				rows = append(rows, []string{c.ID, truncate(c.Name, 40), c.ClientType, c.Visibility})
			}
			printTable(headers, rows)
			dimGray.Printf("\n%d service account(s)\n", len(clients))
			return nil
		},
	}
}

func clientsCreateCmd() *cobra.Command {
	var (
		clientType   string
		redirectURIs []string
		public       bool
		contactEmail string
		termsURL     string
		privacyURL   string
		visibility   string
		description  string
		owner        string
		department   string
		purpose      string
	)
	cmd := &cobra.Command{
		Use:   "create PROJECT_ID NAME",
		Short: "Create a new service account in a project",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAuth(); err != nil {
				return err
			}
			projectID, name := args[0], args[1]
			if len(strings.TrimSpace(name)) < 3 {
				return fmt.Errorf("client name must be at least 3 characters")
			}

			var req createClientRequest
			req.Client.Name = name
			req.Client.Project = projectID
			req.Client.ClientType = clientType
			req.Client.PublicClient = public
			req.Client.RedirectURIs = redirectURIs
			req.Client.Visibility = visibility
			if termsURL != "" || privacyURL != "" {
				req.Client.Links = &struct {
					TermsOfService string `json:"terms_of_service,omitempty"`
					PrivacyPolicy  string `json:"privacy_policy,omitempty"`
				}{
					TermsOfService: termsURL,
					PrivacyPolicy:  privacyURL,
				}
			}

			ctx := context.Background()
			client, err := api.createClient(ctx, req)
			if err != nil {
				return fmt.Errorf("create client: %w", err)
			}

			// Store local metadata
			if description != "" || owner != "" || department != "" || purpose != "" {
				storeClientMeta(client.ID, &ClientMeta{
					Description: description,
					Owner:       owner,
					Department:  department,
					Purpose:     purpose,
				})
			}

			if outputFmt == "json" || outputFmt == "yaml" {
				return printOutput(client)
			}
			printSuccess(fmt.Sprintf("Created service account: %s", bold.Sprint(client.Name)))
			fmt.Printf("  ID:   %s\n", client.ID)
			fmt.Printf("  Type: %s\n", client.ClientType)
			return nil
		},
	}
	cmd.Flags().StringVarP(&clientType, "type", "t", "confidential_client", "client type")
	cmd.Flags().StringArrayVarP(&redirectURIs, "redirect-uri", "r", nil, "redirect URI (repeatable)")
	cmd.Flags().BoolVarP(&public, "public", "p", false, "create as public client")
	cmd.Flags().StringVarP(&contactEmail, "contact-email", "e", "", "contact email")
	cmd.Flags().StringVar(&termsURL, "terms-url", "", "terms of service URL")
	cmd.Flags().StringVar(&privacyURL, "privacy-url", "", "privacy policy URL")
	cmd.Flags().StringVar(&visibility, "visibility", "private", "visibility: private or public")
	cmd.Flags().StringVarP(&description, "description", "d", "", "description (stored locally)")
	cmd.Flags().StringVarP(&owner, "owner", "o", "", "owner (stored locally)")
	cmd.Flags().StringVar(&department, "department", "", "department (stored locally)")
	cmd.Flags().StringVar(&purpose, "purpose", "", "purpose (stored locally)")
	return cmd
}

func clientsUpdateRedirectURIsCmd() *cobra.Command {
	var uris []string
	cmd := &cobra.Command{
		Use:   "update-redirect-uris CLIENT_ID",
		Short: "Replace redirect URIs for a service account",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAuth(); err != nil {
				return err
			}
			clientID := args[0]
			ctx := context.Background()

			existing, err := api.getClient(ctx, clientID)
			if err != nil {
				return fmt.Errorf("get client: %w", err)
			}
			fmt.Printf("Service account: %s (%s)\n", existing.Name, clientID)
			if len(existing.RedirectURIs) > 0 {
				fmt.Println("\nCurrent redirect URIs:")
				for _, u := range existing.RedirectURIs {
					fmt.Printf("  - %s\n", u)
				}
			}

			var req updateClientRequest
			req.Client.RedirectURIs = uris
			updated, err := api.updateClient(ctx, clientID, req)
			if err != nil {
				return fmt.Errorf("update client: %w", err)
			}

			if outputFmt == "json" || outputFmt == "yaml" {
				return printOutput(updated)
			}
			printSuccess("Redirect URIs updated.")
			fmt.Println("\nNew redirect URIs:")
			for _, u := range updated.RedirectURIs {
				fmt.Printf("  - %s\n", u)
			}
			return nil
		},
	}
	cmd.Flags().StringArrayVarP(&uris, "redirect-uri", "r", nil, "new redirect URI (repeatable, replaces all existing)")
	_ = cmd.MarkFlagRequired("redirect-uri")
	return cmd
}

func clientsUpdateMetadataCmd() *cobra.Command {
	var (
		description string
		owner       string
		department  string
		purpose     string
		tags        string
		jsonMeta    string
	)
	cmd := &cobra.Command{
		Use:   "update-metadata CLIENT_ID",
		Short: "Update locally stored metadata for a service account",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientID := args[0]

			// Show current local metadata if any
			current := getClientMeta(clientID)
			if current != nil {
				fmt.Println("Current local metadata:")
				if current.Description != "" {
					fmt.Printf("  description: %s\n", current.Description)
				}
				if current.Owner != "" {
					fmt.Printf("  owner: %s\n", current.Owner)
				}
				if current.Department != "" {
					fmt.Printf("  department: %s\n", current.Department)
				}
				if current.Purpose != "" {
					fmt.Printf("  purpose: %s\n", current.Purpose)
				}
				if len(current.Tags) > 0 {
					fmt.Printf("  tags: %s\n", strings.Join(current.Tags, ", "))
				}
			}

			meta := &ClientMeta{
				Description: description,
				Owner:       owner,
				Department:  department,
				Purpose:     purpose,
				UpdatedAt:   time.Now().UTC().Format(time.RFC3339),
			}
			if tags != "" {
				for _, t := range strings.Split(tags, ",") {
					meta.Tags = append(meta.Tags, strings.TrimSpace(t))
				}
			}
			if jsonMeta != "" {
				extra := make(map[string]string)
				if err := json.Unmarshal([]byte(jsonMeta), &extra); err != nil {
					return fmt.Errorf("parse --json-metadata: %w", err)
				}
				// Apply known keys
				if v, ok := extra["description"]; ok && meta.Description == "" {
					meta.Description = v
				}
				if v, ok := extra["owner"]; ok && meta.Owner == "" {
					meta.Owner = v
				}
			}

			storeClientMeta(clientID, meta)
			printSuccess("Metadata updated.")
			return nil
		},
	}
	cmd.Flags().StringVarP(&description, "description", "d", "", "description")
	cmd.Flags().StringVarP(&owner, "owner", "o", "", "owner")
	cmd.Flags().StringVar(&department, "department", "", "department")
	cmd.Flags().StringVar(&purpose, "purpose", "", "purpose")
	cmd.Flags().StringVar(&tags, "tags", "", "comma-separated tags")
	cmd.Flags().StringVar(&jsonMeta, "json-metadata", "", "JSON object with additional metadata")
	return cmd
}

