package config

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

// HTTPDoer abstracts http.Client for easier testing.
type HTTPDoer interface {
	Do(*http.Request) (*http.Response, error)
}

// VaultClient handles AppRole authentication and secret retrieval.
type VaultClient struct {
	address   string
	namespace string
	mountPath string

	httpClient HTTPDoer
	token      string
}

const (
	vaultAuthPath = "/v1/auth/approle/login"
	defaultTTL    = 5 * time.Second
)

// NewVaultClient builds a client from VaultConfig, ensuring required fields exist.
func NewVaultClient(cfg VaultConfig) (*VaultClient, error) {
	if cfg.Address == "" {
		return nil, errors.New("vault address is required")
	}
	addr, err := normalizeAddress(cfg.Address)
	if err != nil {
		return nil, err
	}
	return &VaultClient{
		address:    addr,
		namespace:  cfg.Namespace,
		mountPath:  defaultMountPath(cfg.MountPath),
		httpClient: &http.Client{Timeout: defaultTTL},
	}, nil
}

func normalizeAddress(raw string) (string, error) {
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid vault address: %w", err)
	}
	return strings.TrimSuffix(u.String(), "/"), nil
}

func defaultMountPath(m string) string {
	if strings.TrimSpace(m) == "" {
		return "secret/data"
	}
	return strings.TrimPrefix(m, "/")
}

// WithHTTPClient overrides the default http.Client (used in tests).
func (c *VaultClient) WithHTTPClient(client HTTPDoer) *VaultClient {
	c.httpClient = client
	return c
}

// Authenticate exchanges AppRole credentials for a Vault token.
func (c *VaultClient) Authenticate(ctx context.Context, roleID, secretID string) error {
	if roleID == "" || secretID == "" {
		return errors.New("roleID and secretID are required for Vault authentication")
	}
	payload := map[string]string{
		"role_id":   roleID,
		"secret_id": secretID,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := c.newRequest(ctx, http.MethodPost, vaultAuthPath, bytes.NewReader(body))
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("vault auth failed: %s (%s)", resp.Status, string(b))
	}
	var parsed struct {
		Auth struct {
			ClientToken string `json:"client_token"`
		} `json:"auth"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return err
	}
	if parsed.Auth.ClientToken == "" {
		return errors.New("vault auth response missing client_token")
	}
	c.token = parsed.Auth.ClientToken
	return nil
}

// ReadSecret fetches a secret from Vault and returns the nested data map.
func (c *VaultClient) ReadSecret(ctx context.Context, secretPath string) (map[string]any, error) {
	if c.token == "" {
		return nil, errors.New("vault client not authenticated")
	}
	fullPath := fmt.Sprintf("/v1/%s/%s", c.mountPath, strings.TrimPrefix(secretPath, "/"))
	req, err := c.newRequest(ctx, http.MethodGet, fullPath, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Vault-Token", c.token)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("vault read failed: %s (%s)", resp.Status, string(b))
	}
	var parsed struct {
		Data struct {
			Data map[string]any `json:"data"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	return parsed.Data.Data, nil
}

func (c *VaultClient) newRequest(ctx context.Context, method, p string, body io.Reader) (*http.Request, error) {
	u := c.address + path.Clean("/"+p)
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.namespace != "" {
		req.Header.Set("X-Vault-Namespace", c.namespace)
	}
	return req, nil
}
