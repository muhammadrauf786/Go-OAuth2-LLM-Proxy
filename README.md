# Go Custom LLM Client (Go OAuth2 LLM Proxy)

![License](https://img.shields.io/badge/license-MIT-blue.svg)

## Description
In enterprise environments, frontend applications and internal microservices shouldn't handle raw LLM API keys. This Go proxy intercepts incoming LLM requests, scrubs the payload to ensure it is valid JSON, and injects a secure OAuth2/Bearer token (mocked via a secure vault pattern) before forwarding the request to the target provider.

## Features
- **Header Injection:** Automatically injects secure `Authorization` headers.
- **Payload Validation:** Parses incoming bodies into structured JSON to prevent malicious injection or malformed requests.
- **Fail-Secure Design:** Refuses to start if the secure vault (environment variable) is missing.

## Setup
1. Install Go 1.20+
2. Set a mock token:
   - Windows (PowerShell): `$env:SECURE_VAULT_TOKEN="super-secret-token"`
   - Linux/Mac: `export SECURE_VAULT_TOKEN="super-secret-token"`
3. Run the tests:
```bash
cd tests
go test
```

## Usage
Run the proxy server:
```bash
go run src/proxy.go
```
