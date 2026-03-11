package main

import (
	"os"
	"strings"
	"testing"
)

func TestNewProxyServer(t *testing.T) {
	os.Unsetenv("SECURE_VAULT_TOKEN")
	_, err := NewProxyServer()
	if err == nil {
		t.Error("Expected error when SECURE_VAULT_TOKEN is missing, got nil")
	} else if !strings.Contains(err.Error(), "FATAL") {
		t.Errorf("Expected FATAL error, got: %v", err)
	}

	os.Setenv("SECURE_VAULT_TOKEN", "test-token")
	proxy, err := NewProxyServer()
	if err != nil {
		t.Errorf("Expected successful initialization, got error: %v", err)
	}
	if proxy.secureToken != "test-token" {
		t.Errorf("Expected token 'test-token', got '%s'", proxy.secureToken)
	}
}
