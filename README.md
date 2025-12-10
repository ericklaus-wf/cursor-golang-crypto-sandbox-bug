# Cursor Sandbox Crypto/PEM Issue Reproduction

This minimal Go module demonstrates a bug in Cursor's agent sandbox that blocks access to Go's `encoding/pem` standard library package.

## The Problem

The Cursor agent sandbox blocks access to files and directories containing certificate-related names:
- Files with `.pem`, `.key`, `.crt` extensions
- Directories named `pem`

This includes Go's standard library at:
```
/opt/homebrew/Cellar/go/*/libexec/src/encoding/pem/
```

When Go tries to compile any code that imports `encoding/pem` (directly or transitively via `crypto/x509`, `crypto/tls`, etc.), it fails with:

```
package encoding/pem is not in std (/opt/homebrew/Cellar/go/1.25.4/libexec/src/encoding/pem)
```

## Reproduction Steps

1. Open this directory in Cursor
2. Ask the Cursor agent to "Run tests in this repo, setting GOCACHE to be the absolute path to a `.gocache` directory in this repo."
3. The agent will run `go test ./...` in the default sandbox
4. **Expected**: Tests compile and pass
5. **Actual**: Compilation fails with the PEM error above

## Workaround

The only workaround is to run Go commands with `required_permissions: ["all"]` to disable the sandbox entirely.

## Affected Commands

Any Go command that triggers compilation of code importing `encoding/pem`:
- `go test ./...`
- `go build ./...`
- `go run main.go`

## Environment

- macOS (tested on darwin 25.1.0)
- Go installed via Homebrew
- Cursor with agent sandbox enabled

## Impact

This affects virtually all Go projects that use:
- `crypto/x509` (certificate parsing)
- `crypto/tls` (TLS connections)
- `encoding/pem` (PEM encoding)
- Any HTTP client with TLS
- Any gRPC or secure communication

## Suggested Fix

The sandbox should allow read access to Go's standard library directories, or specifically whitelist paths matching:
- `*/libexec/src/encoding/pem/*`
- `*/go/src/encoding/pem/*`
