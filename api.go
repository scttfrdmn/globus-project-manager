package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const globusAuthBase = "https://auth.globus.org"

type authAPI struct {
	token      string
	httpClient *http.Client
}

func newAuthAPI(token string) *authAPI {
	return &authAPI{
		token: token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (a *authAPI) do(ctx context.Context, method, path string, body, result any) error {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, globusAuthBase+path, bodyReader)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+a.token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		// Try to extract error detail from Globus error envelope
		var apiErr struct {
			Error  string `json:"error"`
			Detail string `json:"detail"`
			Code   string `json:"code"`
		}
		if jsonErr := json.Unmarshal(respBody, &apiErr); jsonErr == nil && apiErr.Error != "" {
			return fmt.Errorf("HTTP %d: %s — %s", resp.StatusCode, apiErr.Error, apiErr.Detail)
		}
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

func (a *authAPI) get(ctx context.Context, path string, query url.Values, result any) error {
	if len(query) > 0 {
		path = path + "?" + query.Encode()
	}
	return a.do(ctx, http.MethodGet, path, nil, result)
}

func (a *authAPI) post(ctx context.Context, path string, body, result any) error {
	return a.do(ctx, http.MethodPost, path, body, result)
}

func (a *authAPI) put(ctx context.Context, path string, body, result any) error {
	return a.do(ctx, http.MethodPut, path, body, result)
}

func (a *authAPI) delete(ctx context.Context, path string) error {
	return a.do(ctx, http.MethodDelete, path, nil, nil)
}

// ─── Resource methods ─────────────────────────────────────────────────────────

func (a *authAPI) getProjects(ctx context.Context) ([]Project, error) {
	var r projectsResponse
	if err := a.get(ctx, "/v2/api/projects", nil, &r); err != nil {
		return nil, err
	}
	return r.Projects, nil
}

func (a *authAPI) getProject(ctx context.Context, id string) (*Project, error) {
	var r projectResponse
	if err := a.get(ctx, "/v2/api/projects/"+id, nil, &r); err != nil {
		return nil, err
	}
	return &r.Project, nil
}

func (a *authAPI) createProject(ctx context.Context, name, email string) (*Project, error) {
	var body createProjectRequest
	body.Project.DisplayName = name
	body.Project.ContactEmail = email
	var r projectResponse
	if err := a.post(ctx, "/v2/api/projects", body, &r); err != nil {
		return nil, err
	}
	return &r.Project, nil
}

func (a *authAPI) updateProject(ctx context.Context, id string, adminAdd, adminRemove []string) (*Project, error) {
	var body updateProjectRequest
	body.Project.AdminAdd = adminAdd
	body.Project.AdminRemove = adminRemove
	var r projectResponse
	if err := a.put(ctx, "/v2/api/projects/"+id, body, &r); err != nil {
		return nil, err
	}
	return &r.Project, nil
}

func (a *authAPI) getClients(ctx context.Context) ([]GlobusClient, error) {
	var r clientsResponse
	if err := a.get(ctx, "/v2/api/clients", nil, &r); err != nil {
		return nil, err
	}
	return r.Clients, nil
}

func (a *authAPI) getClient(ctx context.Context, id string) (*GlobusClient, error) {
	var r clientResponse
	if err := a.get(ctx, "/v2/api/clients/"+id, nil, &r); err != nil {
		return nil, err
	}
	return &r.Client, nil
}

func (a *authAPI) createClient(ctx context.Context, req createClientRequest) (*GlobusClient, error) {
	var r clientResponse
	if err := a.post(ctx, "/v2/api/clients", req, &r); err != nil {
		return nil, err
	}
	return &r.Client, nil
}

func (a *authAPI) updateClient(ctx context.Context, id string, req updateClientRequest) (*GlobusClient, error) {
	var r clientResponse
	if err := a.put(ctx, "/v2/api/clients/"+id, req, &r); err != nil {
		return nil, err
	}
	return &r.Client, nil
}

func (a *authAPI) getCredentials(ctx context.Context, clientID string) ([]Credential, error) {
	var r credentialsResponse
	if err := a.get(ctx, "/v2/api/clients/"+clientID+"/credentials", nil, &r); err != nil {
		return nil, err
	}
	return r.Credentials, nil
}

func (a *authAPI) createCredential(ctx context.Context, clientID, name string) (*Credential, error) {
	var body createCredentialRequest
	body.Credential.Name = name
	var r credentialResponse
	if err := a.post(ctx, "/v2/api/clients/"+clientID+"/credentials", body, &r); err != nil {
		return nil, err
	}
	return &r.Credential, nil
}

func (a *authAPI) deleteCredential(ctx context.Context, clientID, credID string) error {
	return a.delete(ctx, "/v2/api/clients/"+clientID+"/credentials/"+credID)
}

func (a *authAPI) getIdentitiesByUsername(ctx context.Context, username string) ([]Identity, error) {
	q := url.Values{"usernames": {username}}
	var r identitiesResponse
	if err := a.get(ctx, "/v2/api/identities", q, &r); err != nil {
		return nil, err
	}
	return r.Identities, nil
}

func (a *authAPI) getIdentitiesByID(ctx context.Context, id string) ([]Identity, error) {
	q := url.Values{"ids": {id}}
	var r identitiesResponse
	if err := a.get(ctx, "/v2/api/identities", q, &r); err != nil {
		return nil, err
	}
	return r.Identities, nil
}

func (a *authAPI) getUserInfo(ctx context.Context) (*UserInfo, error) {
	var u UserInfo
	if err := a.get(ctx, "/v2/oauth2/userinfo", nil, &u); err != nil {
		return nil, err
	}
	return &u, nil
}
