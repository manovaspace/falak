---
read_with:
  - handbook/docs/orbit/architecture/contracts.md
  - handbook/docs/orbit/architecture/go-toolchain.md
  - handbook/docs/orbit/architecture/library-design.md
  - handbook/docs/orbit/decisions/002-language-selection.md
---

# fryto ops API

Go backend for Fryto Ops.

## Rules

- Go 1.26 is the toolchain; the module path matches the GitHub repository (`github.com/manovaspace/<repo>`).
- Keep the `internal/domain`, `internal/application` and `internal/infrastructure` layers. `application` depends only on `domain`.
- `domain` imports no infrastructure, framework or I/O library; `infrastructure` is never imported by consumers.
- Export a single public facade; `internal/` stays module-private and semver applies to the facade only.
- Logging uses `log/slog` (stdlib) or `go.uber.org/zap`.
- Migrations use `github.com/pressly/goose/v3`.
