# Product Requirements Document (PRD)

**Project Title:** Go Custom LLM Client (Go OAuth2 LLM Proxy)
**Category:** Python & Go - Advanced AI & Custom Engines
**Target Audience:** Security Engineers, Backend Developers.

## 1. Executive Summary & Objective
Enterprise environments often cannot expose raw API keys (like `OPENAI_API_KEY`) to front-end applications or insecure microservices. This project creates a Go-based REST client/proxy that intercepts incoming requests, strips any insecure credentials, injects a secure OAuth2 or Bearer token from a secure vault (mocked in env variables), and forwards the request to the LLM provider.

## 2. Core Features & Capabilities
- **Credential Injection:** Securely appends the correct Authorization header before proxying.
- **Payload Scrubbing:** Ensures incoming payloads are valid JSON and do not contain malicious overrides.
- **REST Client:** Uses standard Go `net/http` to make robust outgoing requests with timeouts.

## 3. Technical Specifications & Architecture
- **Language:** Go 1.20+
- **Key Libraries:** `net/http`, `encoding/json`, `os`

### 3.1 Required Directory Structure
```text
Go_OAuth2_LLM_Proxy/
├── Go_OAuth2_LLM_Proxy_PRD.md
├── README.md
├── go.mod
├── .gitignore
├── LICENSE
├── src/
│   └── proxy.go
└── tests/
    └── proxy_test.go
```

## 4. Organic Git & Anti-Bot Strategy
- **README Style:** DevSecOps / Enterprise Architecture.
- **Commit Strategy (Backdating Script):**
  - **Commit 1:** Message: `Initial setup for OAuth2 LLM Proxy`.
  - **Commit 2:** Message: `Add HTTP interceptor and header injection`.
  - **Commit 3:** Message: `Implement JSON payload validation`.

## 5. Security & Edge Cases
- **Missing Vault Keys:** If the proxy cannot load its secure keys from the environment, it MUST refuse to start or refuse all incoming traffic rather than failing open.
