# Run inside the api container, e.g. `docker compose run --rm --no-deps api make generate`.

.PHONY: generate build test fmt vet check

# Regenerates code from the API contract. Commit the generated files.
generate:
	oapi-codegen -config oapi-codegen.yaml ../openapi/openapi.yaml
	go mod tidy

build:
	go build -o ./tmp/api ./cmd/api

test:
	go test ./...

fmt:
	gofmt -l -w .

vet:
	go vet ./...

check: vet test
