package config_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"testing"

	"personal/ai-go-gateway/internal/config"
)

type fakeDoer struct {
	fn func(*http.Request) (*http.Response, error)
}

func (f fakeDoer) Do(req *http.Request) (*http.Response, error) {
	return f.fn(req)
}

func TestVaultClientAuthenticateSuccess(t *testing.T) {
	vc, err := config.NewVaultClient(config.VaultConfig{Address: "https://vault.local", Namespace: "team"})
	if err != nil {
		t.Fatalf("NewVaultClient returned error: %v", err)
	}
	body := `{"auth":{"client_token":"token-123"}}`
	callCount := 0
	vc.WithHTTPClient(fakeDoer{fn: func(req *http.Request) (*http.Response, error) {
		callCount++
		if req.URL.Path != "/v1/auth/approle/login" || req.Method != http.MethodPost {
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
		}
		if got := req.Header.Get("X-Vault-Namespace"); got != "team" {
			t.Fatalf("namespace header missing, got %q", got)
		}
		return makeResponse(http.StatusOK, body), nil
	}})

	if err := vc.Authenticate(context.Background(), "role", "secret"); err != nil {
		t.Fatalf("Authenticate returned error: %v", err)
	}
	if callCount != 1 {
		t.Fatalf("expected 1 call, got %d", callCount)
	}
}

func TestVaultClientAuthenticateMissingToken(t *testing.T) {
	vc, _ := config.NewVaultClient(config.VaultConfig{Address: "https://vault.local"})
	vc.WithHTTPClient(fakeDoer{fn: func(req *http.Request) (*http.Response, error) {
		return makeResponse(http.StatusOK, `{"auth":{"client_token":""}}`), nil
	}})

	err := vc.Authenticate(context.Background(), "role", "secret")
	if err == nil {
		t.Fatalf("expected error when token missing")
	}
}

func TestVaultClientReadSecret(t *testing.T) {
	vc, _ := config.NewVaultClient(config.VaultConfig{Address: "https://vault.local", MountPath: "secret/data"})

	// Authenticate first to set the token.
	vc.WithHTTPClient(fakeDoer{fn: func(req *http.Request) (*http.Response, error) {
		return makeResponse(http.StatusOK, `{"auth":{"client_token":"token-xyz"}}`), nil
	}})
	if err := vc.Authenticate(context.Background(), "role", "secret"); err != nil {
		t.Fatalf("Authenticate failed: %v", err)
	}

	vc.WithHTTPClient(fakeDoer{fn: func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("X-Vault-Token") != "token-xyz" {
			t.Fatalf("missing vault token header")
		}
		if req.URL.Path != "/v1/secret/data/api-key" {
			t.Fatalf("unexpected path: %s", req.URL.Path)
		}
		return makeResponse(http.StatusOK, `{"data":{"data":{"key":"value"}}}`), nil
	}})

	secret, err := vc.ReadSecret(context.Background(), "api-key")
	if err != nil {
		t.Fatalf("ReadSecret returned error: %v", err)
	}
	if secret["key"] != "value" {
		t.Fatalf("unexpected secret data: %+v", secret)
	}
}

func TestVaultClientReadSecretWithoutAuth(t *testing.T) {
	vc, _ := config.NewVaultClient(config.VaultConfig{Address: "https://vault.local"})
	if _, err := vc.ReadSecret(context.Background(), "foo"); err == nil {
		t.Fatalf("expected error when token missing")
	}
}

func TestNewVaultClientRequiresAddress(t *testing.T) {
	if _, err := config.NewVaultClient(config.VaultConfig{}); err == nil {
		t.Fatalf("expected error for missing address")
	}
}

func makeResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Status:     fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Body:       io.NopCloser(bytes.NewBufferString(body)),
		Header:     make(http.Header),
	}
}
