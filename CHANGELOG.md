# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-02-26

### Added

- `globus-pm projects list` — list Globus projects with filtering by name, email, ID, or search term
- `globus-pm projects create` — create a new Globus project
- `globus-pm clients list` — list service accounts in a project
- `globus-pm clients create` — create a new service account with optional metadata
- `globus-pm clients update-redirect-uris` — replace redirect URIs on a service account
- `globus-pm clients update-metadata` — manage locally stored metadata (owner, department, purpose, tags)
- `globus-pm credentials list` — list secret keys for a service account
- `globus-pm credentials create` — create a new secret key (displays secret once)
- `globus-pm credentials delete` — delete a secret key (requires `--force`)
- `globus-pm credentials rotate` — rotate a key with configurable transition period
- `globus-pm credentials list-age` — show credential ages with configurable warning threshold
- `globus-pm credentials process-deletions` — delete credentials past their scheduled deletion date
- `globus-pm admin list` — list project administrators with identity resolution
- `globus-pm admin add` — add an administrator by Globus username
- `globus-pm admin remove` — remove an administrator (prevents removing last admin)
- `globus-pm whoami` — show currently authenticated identity
- `globus-pm login` — device authorization flow for interactive authentication
- Output formats: `table` (default), `json`, `yaml` via `--format` flag
- Color output with `--no-color` override
- Authentication via client credentials, static access token, or device flow
- Local config at `~/.config/globus-pm/config.json` for token and metadata persistence
