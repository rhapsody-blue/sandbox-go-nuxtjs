# Run inside the api container, e.g. `docker compose run --rm --no-deps api make generate`.

.PHONY: generate migrate migrate-status seed build test fmt vet check

# Regenerates code from the API contract (oapi-codegen) and the SQL queries
# (sqlc). Commit the generated files.
generate:
	oapi-codegen -config oapi-codegen.yaml ../openapi/openapi.yaml
	sqlc generate
	go mod tidy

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

test:
	go test ./...

fmt:
	gofmt -l -w .

vet:
	go vet ./...

check: vet test
