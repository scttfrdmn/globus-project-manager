package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Config is persisted to ~/.config/globus-pm/config.json.
type Config struct {
	ClientID     string                 `json:"client_id,omitempty"`
	ClientSecret string                 `json:"client_secret,omitempty"`
	AccessToken  string                 `json:"access_token,omitempty"`
	RefreshToken string                 `json:"refresh_token,omitempty"`
	ExpiresAt    int64                  `json:"expires_at,omitempty"`
	CredMeta     map[string]*CredMeta   `json:"credential_metadata,omitempty"`
	ClientMeta   map[string]*ClientMeta `json:"client_metadata,omitempty"`
}

// CredMeta stores local metadata for credential rotation tracking.
type CredMeta struct {
	ClientID          string `json:"client_id"`
	Name              string `json:"name"`
	Created           string `json:"created"`
	RotatedFrom       string `json:"rotated_from,omitempty"`
	RotatedTo         string `json:"rotated_to,omitempty"`
	ScheduledDeletion string `json:"scheduled_deletion,omitempty"`
}

// ClientMeta stores local metadata about a service account.
type ClientMeta struct {
	Description string   `json:"description,omitempty"`
	Owner       string   `json:"owner,omitempty"`
	Department  string   `json:"department,omitempty"`
	Purpose     string   `json:"purpose,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	CreatedAt   string   `json:"created_at,omitempty"`
	UpdatedAt   string   `json:"updated_at,omitempty"`
}

var cfg Config

func defaultConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "globus-pm", "config.json")
}

func loadConfig() error {
	path := cfgFile
	if path == "" {
		path = defaultConfigPath()
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil // no config file is fine
	}
	if err != nil {
		return fmt.Errorf("read config %s: %w", path, err)
	}
	return json.Unmarshal(data, &cfg)
}

func saveConfig() error {
	path := cfgFile
	if path == "" {
		path = defaultConfigPath()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	data, err := json.MarshalIndent(&cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// ─── Credential metadata helpers ─────────────────────────────────────────────

func storeCredMeta(clientID string, cred *Credential) {
	if cfg.CredMeta == nil {
		cfg.CredMeta = make(map[string]*CredMeta)
	}
	created := cred.Created
	if created == "" {
		created = time.Now().UTC().Format(time.RFC3339)
	}
	cfg.CredMeta[cred.ID] = &CredMeta{
		ClientID: clientID,
		Name:     cred.Name,
		Created:  created,
	}
	_ = saveConfig()
}

func removeCredMeta(credID string) {
	if cfg.CredMeta != nil {
		delete(cfg.CredMeta, credID)
		_ = saveConfig()
	}
}

func getCredMeta(credID string) *CredMeta {
	if cfg.CredMeta == nil {
		return nil
	}
	return cfg.CredMeta[credID]
}

func credAgedays(credID string) (int, bool) {
	m := getCredMeta(credID)
	if m == nil {
		return 0, false
	}
	t, err := time.Parse(time.RFC3339, m.Created)
	if err != nil {
		return 0, false
	}
	return int(time.Since(t).Hours() / 24), true
}

// ─── Client metadata helpers ──────────────────────────────────────────────────

func storeClientMeta(clientID string, meta *ClientMeta) {
	if cfg.ClientMeta == nil {
		cfg.ClientMeta = make(map[string]*ClientMeta)
	}
	if existing, ok := cfg.ClientMeta[clientID]; ok {
		if meta.Description != "" {
			existing.Description = meta.Description
		}
		if meta.Owner != "" {
			existing.Owner = meta.Owner
		}
		if meta.Department != "" {
			existing.Department = meta.Department
		}
		if meta.Purpose != "" {
			existing.Purpose = meta.Purpose
		}
		if len(meta.Tags) > 0 {
			existing.Tags = meta.Tags
		}
		existing.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	} else {
		meta.CreatedAt = time.Now().UTC().Format(time.RFC3339)
		cfg.ClientMeta[clientID] = meta
	}
	_ = saveConfig()
}

func getClientMeta(clientID string) *ClientMeta {
	if cfg.ClientMeta == nil {
		return nil
	}
	return cfg.ClientMeta[clientID]
}
