# sandbox-go-nuxtjs

A task management demo: a Go JSON API (`api/`) and a Nuxt SPA (`web/`), sharing the hand-written contract in `openapi/openapi.yaml`.

## Requirements

- Docker Desktop (or another Docker Compose-compatible engine). The host needs neither Go nor Node.js.

## Start

```sh
docker compose up --build
```

| URL | What |
| --- | --- |
| <http://localhost:3006> | Nuxt SPA (dev server; proxies `/api` to the API) |
| <http://localhost:3007/api/health> | Go API |
| <http://localhost:8083> | Swagger UI for `openapi/openapi.yaml` ("Try it out" goes through its own `/api` proxy) |
| `localhost:5438` | PostgreSQL (`postgres` / `postgres`, database `sandbox_go_nuxtjs_development`) |

The API applies pending migrations on start, then rebuilds and restarts on Go changes (air); the SPA hot-reloads (Vite).

## Database

Load the three sample tasks (safe to run again; existing titles are skipped):

```sh
docker compose run --rm api make seed
```

Apply migrations by hand, or check their status:

```sh
docker compose run --rm api make migrate
```

```sh
docker compose run --rm api make migrate-status
```

Migrations live in `api/db/migrations` (goose SQL files), queries in `api/db/queries` (sqlc).

## Tests

Go tests (starts a throwaway PostgreSQL on tmpfs):

```sh
docker compose --profile test run --rm test
```

Pass `go test` arguments to run a subset, e.g. `docker compose --profile test run --rm test -run TestHealth ./internal/httpapi`.

SPA tests (Vitest with `@nuxt/test-utils`) and the type check:

```sh
docker compose run --rm --no-deps web pnpm test
```

```sh
docker compose run --rm --no-deps web pnpm typecheck
```

## Quality checks

Everything for the API: generated-code drift check, golangci-lint (with the gofmt / goimports check), tests against the test database, and govulncheck:

```sh
docker compose --profile test run --rm --entrypoint make test check
```

The same in the `api` container skips the database tests:

```sh
docker compose run --rm --no-deps api make check
```

Single steps: `make lint`, `make lint-fix` (applies fixes and formats), `make vuln`, `make generate-check`.

Everything for the SPA: ESLint, Prettier check, type check, tests, generated-type drift check, and `pnpm audit`:

```sh
docker compose run --rm --no-deps web pnpm check
```

Single steps: `pnpm lint`, `pnpm lint:fix`, `pnpm format` (writes), `pnpm format:check`, `pnpm check:api`.

`govulncheck` and `pnpm audit` need network access. Build the static SPA (`web/.output/public`) with `pnpm generate`.

## Code generation

After editing `openapi/openapi.yaml`, `api/db/queries`, or `api/db/migrations`, regenerate and commit the results. `make generate` runs oapi-codegen and sqlc; `pnpm generate:api` updates the SPA's types from the contract:

```sh
docker compose run --rm --no-deps api make generate
```

```sh
docker compose run --rm --no-deps web pnpm generate:api
```

## Dependencies

After editing `web/package.json`, reinstall in the container:

```sh
docker compose run --rm --no-deps web pnpm install
```

After editing `api/Dockerfile.dev`, rebuild the image (`api` and `test` share it):

```sh
docker compose build api
```

## Environment variables (API)

| Name | Default | Description |
| --- | --- | --- |
| `PORT` | `8080` | Listen port inside the container |
| `LOG_LEVEL` | `info` (`debug` in Compose) | `debug`, `info`, `warn`, or `error` |
| `DATABASE_URL` | set by Compose (required) | PostgreSQL connection string |
| `TEST_DATABASE_URL` | set by the `test` service only | Test database; the database tests skip without it |
