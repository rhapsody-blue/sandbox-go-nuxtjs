# Run inside the api container, e.g. `docker compose run --rm --no-deps api make lint`.
# `make check` with the test database:
#   docker compose --profile test run --rm --entrypoint make test check

.PHONY: generate generate-check migrate migrate-status seed build test lint lint-fix fmt vuln check

# Regenerates code from the API contract (oapi-codegen) and the SQL queries
# (sqlc). Commit the generated files.
generate:
	oapi-codegen -config oapi-codegen.yaml ../openapi/openapi.yaml
	sqlc generate
	go mod tidy

# Fails when the committed generated code is stale (contract, queries, or
# migrations edited without `make generate`). It regenerates in place, so a
# failure leaves the fresh files in the working tree.
generate-check: generate
	@git diff --exit-code -- internal/apigen internal/dbgen go.mod go.sum || \
		(echo "Generated code is out of date: run make generate and commit the result." >&2; exit 1)
	@if git status --porcelain -- internal/apigen internal/dbgen | grep -q .; then \
		echo "Untracked generated files: run make generate and commit the result." >&2; exit 1; \
	fi

# Applies pending migrations to DATABASE_URL.
migrate:
	goose -dir db/migrations postgres "$(DATABASE_URL)" up

migrate-status:
	goose -dir db/migrations postgres "$(DATABASE_URL)" status

# Inserts the sample tasks into DATABASE_URL (idempotent).
seed:
	go run ./cmd/seed

build:
	go build -o ./tmp/api ./cmd/api

# Database tests skip unless TEST_DATABASE_URL is set (the Compose test
# service). -p 1: test packages share one database.
test:
	go test -p 1 ./...

# golangci-lint (govet, staticcheck, errcheck, ...) and the formatting check.
lint:
	golangci-lint run ./...
	golangci-lint fmt --diff ./...

lint-fix:
	golangci-lint run --fix ./...
	golangci-lint fmt ./...

fmt:
	golangci-lint fmt ./...

# Known vulnerabilities in reachable code (needs network access to vuln.go.dev).
vuln:
	govulncheck ./...

# Everything CI would run.
check: generate-check lint test vuln
