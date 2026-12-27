# Go OAuth2 LLM Proxy: Credential Injection Skeleton in Go

A small Go LLM proxy skeleton: it reads one token from an environment variable, refuses to start when the variable is missing, accepts POST chat requests, checks the body is a JSON object, and builds an upstream request with a Bearer Authorization header.

Full write-up: https://muhammadrauf.com/go-oauth2-llm-proxy-api-key/

## Scope, read first

Despite the name, there is no OAuth2 flow here: no grant, token endpoint, refresh, expiry, scope, or vault client. The upstream request is built and then dropped, the provider is never called, and every valid JSON object receives a mock success response. Callers are not authenticated, so do not deploy this with a real provider key. It teaches fail closed startup and header injection only.

## Features

- Fail closed startup: missing `SECURE_VAULT_TOKEN` exits instead of serving
- POST only chat completions route on port 8081
- JSON object body check, invalid or non-object JSON returns 400
- Bearer Authorization header built from the environment token
- Go 1.20+, standard library only

## Installation

```bash
git clone https://github.com/muhammadrauf786/Go-OAuth2-LLM-Proxy.git
cd Go-OAuth2-LLM-Proxy
export SECURE_VAULT_TOKEN=replace-with-a-fake-demo-value
go run src/proxy.go
```

Use a fake value for learning. The demo never calls the provider.

## Usage

Send a POST request with a JSON object body to the chat completions route on port 8081. The response is a fixed mock success body. Adding a real upstream call requires caller authentication, model allowlist, token and body caps, rate limits, spend caps, and timeouts first.

## Testing

The published test layout cannot compile as documented: the tests folder is its own main package and cannot see the src folder main package. Move the handler into an importable package or place tests beside the source before relying on `go test`. The single existing test covers only the constructor. Go was not available in the checking environment on 2026-12-27, so no test run is claimed.

## Limitations

- No OAuth2: one static environment string, no refresh, expiry, scope, or vault lookup
- Provider never called, mock success for every valid JSON object, no streaming
- No caller authentication, rate limit, spend cap, or model allowlist, open proxy if wired up as is
- Payload check is JSON object parsing only, no scrubbing or schema validation
- No body size limit, upstream timeout, context cancellation, TLS, or CORS policy
- Port and upstream endpoint hardcoded, caller Authorization header ignored not stripped
- Module name is a local placeholder, not an importable published path

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Caller authentication plus caps before any real upstream call is the cleanest first contribution.

## License

MIT License. See the `LICENSE` file for details. Copyright holder Shahzad Sial as stated in that file.

Maintainer: Muhammad Rauf. Related LLM gateway and AI automation work: https://muhammadrauf.com/ai-solutions/
