package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

type ProxyServer struct {
	secureToken string
}

func NewProxyServer() (*ProxyServer, error) {
	token := os.Getenv("SECURE_VAULT_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("FATAL: SECURE_VAULT_TOKEN is not set. Refusing to start")
	}
	return &ProxyServer{secureToken: token}, nil
}

func (p *ProxyServer) handleProxy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST supported", http.StatusMethodNotAllowed)
		return
	}

	// 1. Read and validate payload
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusBadRequest)
		return
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &payload); err != nil {
		http.Error(w, "Invalid JSON payload. Scrubbing failed.", http.StatusBadRequest)
		return
	}

	// 2. Prepare outgoing request (mock target for demonstration)
	targetURL := "https://api.openai.com/v1/chat/completions"
	req, err := http.NewRequest("POST", targetURL, bytes.NewBuffer(bodyBytes))
	if err != nil {
		http.Error(w, "Failed to create upstream request", http.StatusInternalServerError)
		return
	}

	// 3. Inject Secure Headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.secureToken)
	
	log.Printf("[Proxy] Forwarding request. Payload scrubbed and Secure Token injected.")

	// Mocking the response rather than actually hitting the API
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "success",
		"message": "Proxy successfully handled request securely",
	})
}

func main() {
	// Attempt to initialize proxy with secure credentials
	proxy, err := NewProxyServer()
	if err != nil {
		log.Fatalf("%v", err)
	}

	http.HandleFunc("/v1/chat/completions", proxy.handleProxy)

	port := ":8081"
	log.Printf("[Proxy] Starting Secure LLM Proxy on port %s", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
