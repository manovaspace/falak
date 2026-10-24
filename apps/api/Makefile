.PHONY: openapi openapi-check

openapi:
	GOWORK=off go run ./cmd/openapi-export
	node ../../scripts/validate-openapi.mjs openapi/openapi.json
	bun run --cwd ../.. api:codegen

openapi-check:
	GOWORK=off go run ./cmd/openapi-export
	node ../../scripts/validate-openapi.mjs openapi/openapi.json
	GOWORK=off go run ./cmd/openapi-check
