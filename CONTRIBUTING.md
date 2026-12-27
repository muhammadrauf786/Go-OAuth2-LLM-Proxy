# Contributing

Thanks for your interest in Go OAuth2 LLM Proxy.

## Setup

- Go 1.20 or newer
- Set a fake `SECURE_VAULT_TOKEN` value for local learning, never a real provider key in an unauthenticated proxy
- `go run src/proxy.go`

## Process

- Open an issue first for authentication, upstream call, or policy changes.
- No real upstream call without caller authentication, caps, and timeouts in the same change.
- Every behaviour change needs tests beside the source package, including failure cases.
- Keep limitations honest in README: mock behaviour must never be presented as a secure gateway.
