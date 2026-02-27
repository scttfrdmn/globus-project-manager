package main

import (
	"bufio"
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

// runDeviceAuthFlow performs the OAuth2 device authorization flow and saves the token.
func runDeviceAuthFlow() error {
	nativeClientID := os.Getenv("GLOBUS_PM_NATIVE_CLIENT_ID")
	if nativeClientID == "" {
		nativeClientID = defaultNativeClientID
	}

	// Step 1: Request device code
	data := url.Values{
		"client_id": {nativeClientID},
		"scope":     {manageProjectsScope + " openid profile email"},
	}
	resp, err := http.PostForm(globusAuthBase+"/v2/oauth2/authorize?response_type=device_code",
		data)
	if err != nil {
		return fmt.Errorf("device code request: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var deviceResp struct {
		DeviceCode              string `json:"device_code"`
		UserCode                string `json:"user_code"`
		VerificationURI         string `json:"verification_uri"`
		VerificationURIComplete string `json:"verification_uri_complete"`
		ExpiresIn               int    `json:"expires_in"`
		Interval                int    `json:"interval"`
		Error                   string `json:"error"`
		ErrorDescription        string `json:"error_description"`
	}
	if err := json.Unmarshal(body, &deviceResp); err != nil {
		return fmt.Errorf("decode device code response: %w", err)
	}
	if deviceResp.Error != "" {
		return fmt.Errorf("device code error: %s — %s", deviceResp.Error, deviceResp.ErrorDescription)
	}

	// Step 2: Prompt user
	boldCyan.Printf("\nTo authenticate, visit:\n")
	fmt.Printf("  %s\n", deviceResp.VerificationURIComplete)
	fmt.Printf("\nOr go to %s and enter code: %s\n", deviceResp.VerificationURI, deviceResp.UserCode)
	fmt.Print("\nPress Enter after authorizing...")
	bufio.NewReader(os.Stdin).ReadString('\n')

	// Step 3: Poll for token
	interval := deviceResp.Interval
	if interval < 5 {
		interval = 5
	}
	deadline := time.Now().Add(time.Duration(deviceResp.ExpiresIn) * time.Second)

	for time.Now().Before(deadline) {
		tok, expiresAt, err := pollDeviceToken(nativeClientID, deviceResp.DeviceCode)
		if err != nil {
			if strings.Contains(err.Error(), "authorization_pending") {
				time.Sleep(time.Duration(interval) * time.Second)
				continue
			}
			return err
		}
		cfg.AccessToken = tok
		cfg.ExpiresAt = expiresAt
		if err := saveConfig(); err != nil {
			fmt.Fprintf(os.Stderr, "warning: could not save config: %v\n", err)
		}
		fmt.Println("Authenticated successfully.")
		return nil
	}
	return fmt.Errorf("device code expired")
}

func pollDeviceToken(clientID, deviceCode string) (token string, expiresAt int64, err error) {
	data := url.Values{
		"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
		"device_code": {deviceCode},
		"client_id":   {clientID},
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
	if err := json.Unmarshal(body, &result); err != nil {
		return "", 0, err
	}
	if result.Error != "" {
		return "", 0, fmt.Errorf("%s", result.Error)
	}
	return result.AccessToken, time.Now().Unix() + result.ExpiresIn, nil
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
			return runDeviceAuthFlow()
		},
	}
}

