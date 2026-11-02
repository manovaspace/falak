.PHONY: openapi openapi-check sqlc-check

SQLC_VERSION := v1.31.1

openapi:
	GOWORK=off go run ./cmd/openapi-export
	node ../../scripts/validate-openapi.mjs openapi/openapi.json
	bun run --cwd ../.. api:codegen

openapi-check:
	GOWORK=off go run ./cmd/openapi-export
	node ../../scripts/validate-openapi.mjs openapi/openapi.json
	GOWORK=off go run ./cmd/openapi-check

# Regenerate sqlc and fail when the committed generated code drifts.
sqlc-check:
	GOWORK=off go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) generate
	git diff --exit-code -- internal/sqlcgen
