# Security Demo — Intentional Vulnerabilities

**WARNING: This directory contains deliberately insecure code for security scanning demos, SAST/DAST training, and vulnerability assessment exercises only.**

These files are **not imported** by the Grafana application and must **never** be wired into production routes or builds.

## Included vulnerability patterns

| Category | Location | Pattern |
| -------- | -------- | ------- |
| SQL injection | `backend/sqli.go` | Unsanitized user input in SQL query |
| Hardcoded secrets | `backend/secrets.go` | API keys and passwords in source |
| Path traversal | `backend/path_traversal.go` | User-controlled file paths |
| Command injection | `backend/command_injection.go` | Shell execution with user input |
| SSRF | `backend/ssrf.go` | Unrestricted outbound HTTP requests |
| Weak cryptography | `backend/weak_crypto.go` | MD5 password hashing, ECB mode |
| Missing authentication | `backend/insecure_auth.go` | Sensitive endpoints without auth |
| XSS | `frontend/XssDemo.tsx` | `dangerouslySetInnerHTML` with user input |
| Insecure storage | `frontend/insecureStorage.ts` | Secrets in localStorage |
| Open redirect | `frontend/openRedirect.ts` | Unvalidated redirect URLs |

## Usage

Point your security scanner at this directory. Do not deploy or enable these endpoints in any environment.
