package main

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const (
	envClientID     = "GLOBUS_CLIENT_ID"
	envClientSecret = "GLOBUS_CLIENT_SECRET"
	envAccessToken  = "GLOBUS_ACCESS_TOKEN"

	// Public native app client ID for device auth flow.
	// Users can override with GLOBUS_PM_NATIVE_CLIENT_ID.
	defaultNativeClientID = "95fb3ce0-bd87-4665-ad5b-a9c5be576e73"

	manageProjectsScope = "urn:globus:auth:scope:auth.globus.org:manage_projects"
)

func initAuth() (*authAPI, error) {
	if err := loadConfig(); err != nil {
		return nil, err
	}

	// 1. Client credentials from env
	clientID := os.Getenv(envClientID)
	clientSecret := os.Getenv(envClientSecret)
	if clientID == "" {
		clientID = cfg.ClientID
	}
	if clientSecret == "" {
		clientSecret = cfg.ClientSecret
	}
	if clientID != "" && clientSecret != "" {
		tok, err := clientCredentialsToken(clientID, clientSecret, manageProjectsScope)
		if err != nil {
			return nil, fmt.Errorf("client credentials auth: %w", err)
		}
		return newAuthAPI(tok), nil
	}

	// 2. Static access token from env
	if tok := os.Getenv(envAccessToken); tok != "" {
		return newAuthAPI(tok), nil
	}

	// 3. Static access token from config
	if cfg.AccessToken != "" {
		if cfg.ExpiresAt == 0 || time.Now().Unix() < cfg.ExpiresAt-60 {
			return newAuthAPI(cfg.AccessToken), nil
		}
	}

	return nil, fmt.Errorf(
		"no credentials found — set %s/%s, %s, or run 'globus-pm login'",
		envClientID, envClientSecret, envAccessToken,
	)
}

// clientCredentialsToken obtains a token via the OAuth2 client credentials flow.
func clientCredentialsToken(clientID, clientSecret, scope string) (string, error) {
	data := url.Values{
		"grant_type": {"client_credentials"},
		"scope":      {scope},
	}
	req, err := http.NewRequest(http.MethodPost, globusAuthBase+"/v2/oauth2/token",
		strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(clientID, clientSecret)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("token request: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var result struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
		ErrorDesc   string `json:"error_description"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("decode token response: %w", err)
	}
	if result.Error != "" {
		return "", fmt.Errorf("%s: %s", result.Error, result.ErrorDesc)
	}
	if result.AccessToken == "" {
		return "", fmt.Errorf("no access_token in response")
	}
	return result.AccessToken, nil
}

// nativeAppRedirectURI is Globus's standard redirect URI for native/CLI apps.
// It displays the auth code to the user so they can paste it back.
const nativeAppRedirectURI = "https://auth.globus.org/v2/web/auth-code"

// runLoginFlow performs the Globus native app authorization code + PKCE flow.
func runLoginFlow() error {
	nativeClientID := os.Getenv("GLOBUS_PM_NATIVE_CLIENT_ID")
	if nativeClientID == "" {
		nativeClientID = defaultNativeClientID
	}

	// Generate PKCE code verifier + challenge
	verifier, challenge, err := pkce()
	if err != nil {
		return fmt.Errorf("generate PKCE: %w", err)
	}

	// Build authorization URL
	params := url.Values{
		"client_id":             {nativeClientID},
		"response_type":         {"code"},
		"scope":                 {manageProjectsScope + " openid profile email"},
		"redirect_uri":          {nativeAppRedirectURI},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
	}
	authURL := globusAuthBase + "/v2/oauth2/authorize?" + params.Encode()

	boldCyan.Printf("\nTo authenticate, visit:\n\n")
	fmt.Printf("  %s\n\n", authURL)
	fmt.Print("Enter the authorization code: ")

	reader := bufio.NewReader(os.Stdin)
	code, _ := reader.ReadString('\n')
	code = strings.TrimSpace(code)
	if code == "" {
		return fmt.Errorf("no authorization code entered")
	}

	// Exchange code for tokens
	tok, expiresIn, err := exchangeCode(nativeClientID, code, verifier)
	if err != nil {
		return fmt.Errorf("token exchange: %w", err)
	}

	cfg.AccessToken = tok
	cfg.ExpiresAt = time.Now().Unix() + expiresIn
	if err := saveConfig(); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not save config: %v\n", err)
	}
	printSuccess("Authenticated successfully.")
	return nil
}

// pkce generates a random PKCE code verifier and its SHA-256 challenge.
func pkce() (verifier, challenge string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return
	}
	verifier = base64.RawURLEncoding.EncodeToString(b)
	h := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(h[:])
	return
}

// exchangeCode exchanges an authorization code for an access token.
func exchangeCode(clientID, code, verifier string) (token string, expiresIn int64, err error) {
	data := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {nativeAppRedirectURI},
		"client_id":     {clientID},
		"code_verifier": {verifier},
	}
	resp, err := http.PostForm(globusAuthBase+"/v2/oauth2/token", data)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var result struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
		Error       string `json:"error"`
		ErrorDesc   string `json:"error_description"`
	}
	if err = json.Unmarshal(body, &result); err != nil {
		return "", 0, fmt.Errorf("decode: %w", err)
	}
	if result.Error != "" {
		return "", 0, fmt.Errorf("%s: %s", result.Error, result.ErrorDesc)
	}
	return result.AccessToken, result.ExpiresIn, nil
}

// loginCmd handles the `globus-pm login` command.
func loginCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Authenticate with Globus via device authorization flow",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := loadConfig(); err != nil {
				return err
			}
			return runLoginFlow()
		},
	}
}

