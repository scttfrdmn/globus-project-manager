package main

// Project represents a Globus Auth project.
type Project struct {
	ID           string   `json:"id"`
	DisplayName  string   `json:"display_name"`
	ContactEmail string   `json:"contact_email"`
	Description  string   `json:"description,omitempty"`
	AdminIDs     []string `json:"admin_ids,omitempty"`
	CreatedAt    string   `json:"created_at,omitempty"`
}

// GlobusClient represents a Globus Auth client (service account).
type GlobusClient struct {
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	ProjectID    string      `json:"project"`
	ClientType   string      `json:"client_type,omitempty"`
	PublicClient bool        `json:"public_client"`
	RedirectURIs []string    `json:"redirect_uris,omitempty"`
	Visibility   string      `json:"visibility,omitempty"`
	Links        ClientLinks `json:"links,omitempty"`
}

// ClientLinks holds optional URL metadata for a client.
type ClientLinks struct {
	PrivacyPolicy  string `json:"privacy_policy,omitempty"`
	TermsOfService string `json:"terms_of_service,omitempty"`
}

// Credential represents a client secret key.
type Credential struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Secret string `json:"secret,omitempty"` // only present on create
	Client string `json:"client,omitempty"`
	// The API returns "created" not "created_at"
	Created string `json:"created,omitempty"`
}

// Identity represents a Globus Auth identity.
type Identity struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name,omitempty"`
	Email    string `json:"email,omitempty"`
}

// UserInfo is returned by /v2/oauth2/userinfo.
type UserInfo struct {
	Sub      string `json:"sub"`
	Username string `json:"preferred_username"`
	Name     string `json:"name"`
	Email    string `json:"email"`
}

// ─── Request body types ──────────────────────────────────────────────────────

type createProjectRequest struct {
	Project struct {
		DisplayName  string `json:"display_name"`
		ContactEmail string `json:"contact_email"`
	} `json:"project"`
}

type updateProjectRequest struct {
	Project struct {
		AdminAdd    []string `json:"admin_add,omitempty"`
		AdminRemove []string `json:"admin_remove,omitempty"`
	} `json:"project"`
}

type createClientRequest struct {
	Client struct {
		Name         string   `json:"name"`
		Project      string   `json:"project"`
		ClientType   string   `json:"client_type,omitempty"`
		PublicClient bool     `json:"public_client,omitempty"`
		RedirectURIs []string `json:"redirect_uris,omitempty"`
		Visibility   string   `json:"visibility,omitempty"`
		Links        *struct {
			TermsOfService string `json:"terms_of_service,omitempty"`
			PrivacyPolicy  string `json:"privacy_policy,omitempty"`
		} `json:"links,omitempty"`
	} `json:"client"`
}

type updateClientRequest struct {
	Client struct {
		RedirectURIs []string `json:"redirect_uris,omitempty"`
		Name         string   `json:"name,omitempty"`
	} `json:"client"`
}

type createCredentialRequest struct {
	Credential struct {
		Name string `json:"name"`
	} `json:"credential"`
}

// ─── Response envelope types ─────────────────────────────────────────────────

type projectsResponse struct {
	Projects []Project `json:"projects"`
}

type projectResponse struct {
	Project Project `json:"project"`
}

type clientsResponse struct {
	Clients []GlobusClient `json:"clients"`
}

type clientResponse struct {
	Client GlobusClient `json:"client"`
}

type credentialsResponse struct {
	Credentials []Credential `json:"credentials"`
}

type credentialResponse struct {
	Credential Credential `json:"credential"`
}

type identitiesResponse struct {
	Identities []Identity `json:"identities"`
}
