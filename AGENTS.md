# Agent guidance

## Documentation maintenance

- Keep `README.md` (how to run things) and this file (how the code is organized and why) in sync with the code. Update them in the same change that makes them stale.
- All comments and strings in source code are in English.

## Project overview

A task management demo with the same CRUD features and a similar (simple) UI as `sandbox-cakephp`, `sandbox-rails-hotwire`, `sandbox-rails-vuejs-inertia`, `sandbox-bun-hono-react-router`, and `sandbox-nextjs`, built as a monorepo:

- `api/`: Go JSON API (standard `net/http`, oapi-codegen, pgx + sqlc, goose) on PostgreSQL.
- `web/`: Nuxt SPA (`ssr: false`, Vue 3, Tailwind CSS v4).
- `openapi/openapi.yaml`: the hand-written API contract. Both sides generate their types from it.

Where things come from:

- API contract and behavior (status codes, error bodies, validation messages): `sandbox-bun-hono-react-router` and `sandbox-swift-axum`, without authentication.
- Screens, components, Tailwind theme, and `utils/ui.ts`: `sandbox-rails-vuejs-inertia` (`app/frontend/`), which is also Vue 3 + Tailwind v4.
- Visible texts follow `sandbox-rails-hotwire` ("Create and manage your tasks.", "No tasks yet", "Task not found.", ...).

### Roadmap

| Phase | Scope | Status |
| --- | --- | --- |
| 0 | Compose, API skeleton (`/api/health`), Nuxt skeleton (layout, dev proxy), OpenAPI contract and code generation | Done |
| 1 | Task CRUD API (migration, sqlc, validation, seed) and Go integration tests | |
| 2 | Nuxt CRUD screens ported from the inertia sandbox, Vitest | |
| 3 | Lint / vulnerability checks, generated-code drift checks, docs | |

Out of scope: authentication, JSON logs, E2E tests, Git hooks, Dev Container, production Dockerfile, Storybook, CI, `priority` / `dueDate` UI.

### Shared specs

- Task fields `id`, `title`, `description`, `status`, `priority`, `dueDate`, `createdAt`, `updatedAt`. The UI edits only title, description, and status.
- `status` is `TODO` / `IN_PROGRESS` / `DONE`, labeled "To do" / "In progress" / "Done".
- The title is trimmed, then required with 1–200 characters. The description is optional, with at most 2000 characters. Status is set only when editing.
- Unknown, malformed (non-UUID), and deleted task IDs all return 404 "Task not found".

## Runtime and dependencies

- Everything runs in Docker Compose; the host needs neither Go nor Node.js.
- Compose services:
  - `api`: `air` rebuilds and restarts the API on Go changes (polling, so it works on any bind mount). Host port 3007, container port 8080.
  - `web`: `pnpm install --frozen-lockfile && pnpm dev`. Host port 3006, container port 3000. Nitro's `devProxy` forwards `/api` to `API_PROXY_TARGET` (`http://api:8080/api`), so the browser uses one origin and the API needs no CORS.
  - `postgres`: PostgreSQL 17, host port 5438, database `sandbox_go_nuxtjs_development`.
  - `postgres-test` (profile `test`): throwaway database on tmpfs, no host port.
  - `openapi`: Swagger UI on host port 8083. Its nginx template (`docker/openapi.conf.template`, from `sandbox-swift-axum`) proxies `/api/` to `api:8080`.
  - `test` (profile `test`): runs `go test` with the given arguments (default `./...`) against `postgres-test`.
- Caches live in named volumes: `go_mod` (`/go/pkg/mod`), `go_build` (`/root/.cache/go-build`), `web_node_modules`, and `pnpm_store` (`pnpm_config_store_dir=/pnpm-store`, so pnpm never creates a store inside the bind mount).
- `api/Dockerfile.dev` pins Go (`golang:1.27.4-bookworm`) and installs `air`, `oapi-codegen`, `goose`, and `sqlc` with `go install`. They are not `tool` directives in `go.mod`, so their large dependency graphs stay out of the API module.
- `web/Dockerfile.dev` pins Node.js 26 and installs pnpm with npm (Node.js 25+ ships no Corepack). `web/pnpm-workspace.yaml` allows only esbuild's install script.
- TypeScript is pinned to 6.0 (as in `sandbox-rails-vuejs-inertia`) because `vue-tsc` (Volar, `typescript <7`) does not support TypeScript 7 yet. `openapi-typescript` 7 declares `typescript ^5.x` but produces the same output on 6, so `pnpm-workspace.yaml` allows 6 through `peerDependencyRules`.
- `@types/node` is a dev dependency for `nuxt.config.ts` (`process.env`); `pnpm exec nuxi typecheck` type-checks the app and the config.
- API environment: `PORT` (default 8080), `LOG_LEVEL` (`debug` / `info` / `warn` / `error`, default `info`; Compose sets `debug`), `DATABASE_URL`, `TEST_DATABASE_URL`.

## API contract and code generation

- `openapi/openapi.yaml` is OpenAPI **3.0.3** (not 3.1 like the Hono contract): oapi-codegen's parser handles 3.0 reliably. Nullable fields use `nullable: true` instead of `type: [..., "null"]`.
- The task path parameter `id` is a plain string, so a non-UUID ID reaches the handler and returns 404 like a missing task (not a 400 from parameter parsing).
- Go: `make generate` (in the `api` container) runs oapi-codegen with `api/oapi-codegen.yaml` and writes `api/internal/apigen/apigen.gen.go`: models, the strict server interface, and `net/http` routing. `nullable-type: true` turns optional nullable fields into `nullable.Nullable[T]`, so `PUT` can tell an omitted `description` from `null`.
- Nuxt: `pnpm generate:api` runs openapi-typescript and writes `web/app/types/api.d.ts`. `web/app/utils/api.ts` wraps it in an `openapi-fetch` client with `baseUrl: '/api'`.
- Generated files are committed. After editing the contract, run both generators in the same change.

## API structure (`api/`)

- `cmd/api/main.go`: loads config, sets the default `slog` text logger, runs `http.Server` with timeouts, and shuts down gracefully on SIGINT / SIGTERM.
- `internal/config`: environment variables.
- `internal/apigen`: generated code only. Never edit it by hand.
- `internal/httpapi`:
  - `router.go`: `NewHandler()` mounts the generated routes under `/api` on a `http.ServeMux` and adds a catch-all that returns JSON 404 `{"error":"Not Found"}` (also for known paths with an unsupported method, like Hono). Request body decode errors become 400 `{"error":"Malformed JSON in request body"}`; handler errors become 500 `{"error":"Internal Server Error"}` and are logged.
  - `server.go`: `Server` implements `apigen.StrictServerInterface`. In Phase 0 the task operations return an error (500); Phase 1 implements them.

## Web structure (`web/`)

- `nuxt.config.ts`: `ssr: false`, Tailwind via `@tailwindcss/vite`, components auto-registered without path prefixes (`<PageContent>`, not `<LayoutPageContent>`), and the `/api` dev proxy.
- `app/app.vue`: `<NuxtLayout>` + `<NuxtPage>`.
- `app/layouts/default.vue`: the sidebar layout, ported from the inertia sandbox's `AppLayout.vue` without the user menu.
- `app/assets/css/main.css`: Tailwind entry and theme tokens (copied from the inertia sandbox).
- `app/utils/`: auto-imported helpers. `ui.ts` (button / field / card class sets), `routes.ts` (client paths), `api.ts` (typed API client and `Task` / `TaskStatus` types).
- `app/pages/index.vue`: Phase 0 placeholder that shows the API health through the proxy.
