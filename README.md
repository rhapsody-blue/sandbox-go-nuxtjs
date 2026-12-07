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

The API rebuilds and restarts on Go changes (air); the SPA hot-reloads (Vite).

## Tests

Go tests (starts a throwaway PostgreSQL on tmpfs):

```sh
docker compose --profile test run --rm test
```

Pass `go test` arguments to run a subset, e.g. `docker compose --profile test run --rm test -run TestHealth ./internal/httpapi`.

Vet and test without the test database:

```sh
docker compose run --rm --no-deps api make check
```

## Code generation

After editing `openapi/openapi.yaml`, regenerate both sides and commit the results:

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

## Environment variables (API)

| Name | Default | Description |
| --- | --- | --- |
| `PORT` | `8080` | Listen port inside the container |
| `LOG_LEVEL` | `info` (`debug` in Compose) | `debug`, `info`, `warn`, or `error` |
| `DATABASE_URL` | set by Compose | PostgreSQL connection string |
| `TEST_DATABASE_URL` | set by Compose | Connection string of the test database |
