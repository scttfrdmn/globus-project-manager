# globus-pm

A CLI for managing Globus Auth API v2 resources: projects, service accounts (clients), credentials, and project administrators.

## Installation

```bash
go install github.com/scttfrdmn/globus-project-manager@latest
```

Or build from source:

```bash
git clone https://github.com/scttfrdmn/globus-project-manager
cd globus-project-manager
go build -o globus-pm .
```

## Authentication

`globus-pm` supports three authentication methods (tried in order):

### 1. Client Credentials (recommended for automation)

```bash
export GLOBUS_CLIENT_ID=your-client-id
export GLOBUS_CLIENT_SECRET=your-client-secret
globus-pm projects list
```

Or set in `~/.config/globus-pm/config.json`:

```json
{
  "client_id": "your-client-id",
  "client_secret": "your-client-secret"
}
```

### 2. Static Access Token

```bash
export GLOBUS_ACCESS_TOKEN=your-token
globus-pm projects list
```

### 3. Device Authorization Flow (interactive)

```bash
globus-pm login
```

This opens a browser flow and saves the token to `~/.config/globus-pm/config.json`.

## Quick Start

```bash
# Authenticate
globus-pm login

# Check who you are
globus-pm whoami

# List your projects
globus-pm projects list

# Create a project
globus-pm projects create "My Research Project" --email admin@example.com

# List service accounts in a project
globus-pm clients list <project-id>

# Create a service account
globus-pm clients create <project-id> "my-service-account"

# Create credentials for a service account
globus-pm credentials create <client-id> "production-key"

# Rotate credentials (creates new, schedules old for deletion after 7 days)
globus-pm credentials rotate <client-id> <credential-id>

# Process scheduled deletions
globus-pm credentials process-deletions --force
```

## Command Reference

### Global Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--config` | `~/.config/globus-pm/config.json` | Config file path |
| `--format`, `-f` | `table` | Output format: `table`, `json`, `yaml` |
| `--no-color` | false | Disable color output |

### `globus-pm login`

Authenticate via the Globus device authorization flow.

### `globus-pm whoami`

Show the currently authenticated identity.

### `globus-pm projects`

| Command | Description |
|---------|-------------|
| `projects list` | List all projects you administer |
| `projects create NAME --email EMAIL` | Create a new project |

**Filter flags for `projects list`:**
- `--search`, `-s`: Search names and descriptions
- `--name`, `-n`: Filter by name (partial match)
- `--email`, `-e`: Filter by contact email (partial match)
- `--id`: Filter by exact project ID

### `globus-pm clients`

| Command | Description |
|---------|-------------|
| `clients list PROJECT_ID` | List service accounts in a project |
| `clients create PROJECT_ID NAME` | Create a new service account |
| `clients update-redirect-uris CLIENT_ID` | Replace redirect URIs |
| `clients update-metadata CLIENT_ID` | Update locally stored metadata |

**Flags for `clients create`:**
- `--type`, `-t`: Client type (default: `confidential_client`)
- `--redirect-uri`, `-r`: Redirect URI (repeatable)
- `--public`, `-p`: Create as public client
- `--visibility`: `private` or `public` (default: `private`)
- `--description`, `-d`: Description (stored locally)
- `--owner`, `-o`: Owner (stored locally)
- `--department`: Department (stored locally)
- `--purpose`: Purpose (stored locally)

### `globus-pm credentials` (alias: `creds`)

| Command | Description |
|---------|-------------|
| `credentials list CLIENT_ID` | List secret keys |
| `credentials create CLIENT_ID NAME` | Create a new secret key |
| `credentials delete CLIENT_ID CREDENTIAL_ID` | Delete a secret key |
| `credentials rotate CLIENT_ID CREDENTIAL_ID` | Rotate a secret key |
| `credentials list-age CLIENT_ID` | Show credential ages |
| `credentials process-deletions` | Delete overdue scheduled deletions |

**Flags for `credentials rotate`:**
- `--name`, `-n`: Name for new credential
- `--transition-days`, `-t`: Days before old key is eligible for deletion (default: 7)

### `globus-pm admin`

| Command | Description |
|---------|-------------|
| `admin list PROJECT_ID` | List project administrators |
| `admin add PROJECT_ID USERNAME` | Add an admin by Globus username |
| `admin remove PROJECT_ID IDENTITY_ID` | Remove an admin by identity ID |

## Output Formats

All commands support `--format json` and `--format yaml` for machine-readable output:

```bash
globus-pm projects list --format json | jq '.[].id'
globus-pm clients list <project-id> --format yaml
```

## Environment Variables

| Variable | Description |
|----------|-------------|
| `GLOBUS_CLIENT_ID` | OAuth2 client ID for client credentials flow |
| `GLOBUS_CLIENT_SECRET` | OAuth2 client secret for client credentials flow |
| `GLOBUS_ACCESS_TOKEN` | Static access token |
| `GLOBUS_PM_NATIVE_CLIENT_ID` | Override the native client ID for device auth flow |

## License

Apache 2.0. See [LICENSE](LICENSE).
