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
| 1 | Task CRUD API (migration, sqlc, validation, seed) and Go integration tests | Done |
| 2 | Nuxt CRUD screens ported from the inertia sandbox, Vitest | Done |
| 3 | Lint / vulnerability checks, generated-code drift checks, docs | Done |

Out of scope: authentication, JSON logs, E2E tests, Git hooks, Dev Container, production Dockerfile, Storybook, CI, `priority` / `dueDate` UI.

### Shared specs

- Task fields `id`, `title`, `description`, `status`, `priority`, `dueDate`, `createdAt`, `updatedAt`. The UI edits only title, description, and status.
- `status` is `TODO` / `IN_PROGRESS` / `DONE`, labeled "To do" / "In progress" / "Done".
- The title is trimmed, then required with 1–200 characters. The description is optional, with at most 2000 characters. Status is set only when editing.
- Unknown, malformed (non-UUID), and deleted task IDs all return 404 "Task not found".
- API error bodies and messages follow the Hono and axum backends: "Request validation failed" with `issues` (`path`, `message`), "Malformed JSON in request body", "Task not found", "Not Found", "Internal Server Error". Timestamps are UTC with millisecond precision (`2026-12-02T12:00:00.123Z`, JavaScript's `toISOString()`).

## Runtime and dependencies

- Everything runs in Docker Compose; the host needs neither Go nor Node.js.
- Compose services:
  - `api`: applies pending migrations (`make migrate`), then `air` rebuilds and restarts the API on Go changes (polling, so it works on any bind mount). Host port 3007, container port 8080.
  - `web`: `pnpm install --frozen-lockfile && pnpm dev`. Host port 3006, container port 3000. Nitro's `devProxy` forwards `/api` to `API_PROXY_TARGET` (`http://api:8080/api`), so the browser uses one origin and the API needs no CORS.
  - `postgres`: PostgreSQL 17, host port 5438, database `sandbox_go_nuxtjs_development`.
  - `postgres-test` (profile `test`): throwaway database on tmpfs, no host port.
  - `openapi`: Swagger UI on host port 8083. Its nginx template (`docker/openapi.conf.template`, from `sandbox-swift-axum`) proxies `/api/` to `api:8080`. The `openapi/` directory is mounted, not the file: a single-file bind mount keeps serving the old inode (or nothing) after an editor replaces `openapi.yaml`.
  - `test` (profile `test`): runs `go test -p 1` with the given arguments (default `./...`) against `postgres-test`. Only this service sets `TEST_DATABASE_URL`; without it the database tests skip, so `make check` in the `api` container runs just the rest.
- Caches live in named volumes: `go_mod` (`/go/pkg/mod`), `go_build` (`/root/.cache/go-build`), `web_node_modules`, and `pnpm_store` (`pnpm_config_store_dir=/pnpm-store`, so pnpm never creates a store inside the bind mount).
- `api/Dockerfile.dev` pins Go (`golang:1.27.4-bookworm`) and installs `air`, `oapi-codegen`, `goose`, `sqlc`, `golangci-lint`, and `govulncheck` with `go install`. `api` and `test` share the image `sandbox-go-nuxtjs-api-dev`, so rebuilding either updates both. They are not `tool` directives in `go.mod`, so their large dependency graphs stay out of the API module. The goose library is a regular dependency only because the tests apply migrations with it.
- `web/Dockerfile.dev` pins Node.js 26 and installs pnpm with npm (Node.js 25+ ships no Corepack). `web/pnpm-workspace.yaml` allows only esbuild's install script.
- TypeScript is pinned to 6.0 (as in `sandbox-rails-vuejs-inertia`) because `vue-tsc` (Volar, `typescript <7`) does not support TypeScript 7 yet. `openapi-typescript` 7 declares `typescript ^5.x` but produces the same output on 6, so `pnpm-workspace.yaml` allows 6 through `peerDependencyRules`.
- `@types/node` is a dev dependency for `nuxt.config.ts` (`process.env`); `pnpm exec nuxi typecheck` type-checks the app and the config.
- API environment: `PORT` (default 8080), `LOG_LEVEL` (`debug` / `info` / `warn` / `error`, default `info`; Compose sets `debug`), `DATABASE_URL` (required), `TEST_DATABASE_URL` (tests only).

## API contract and code generation

- `openapi/openapi.yaml` is OpenAPI **3.0.3** (not 3.1 like the Hono contract): oapi-codegen's parser handles 3.0 reliably. Nullable fields use `nullable: true` instead of `type: [..., "null"]`.
- The task path parameter `id` is a plain string, so a non-UUID ID reaches the handler and returns 404 like a missing task (not a 400 from parameter parsing).
- Go: `make generate` (in the `api` container) runs oapi-codegen with `api/oapi-codegen.yaml` (models, `ServerInterface`, and `net/http` routing with path parameters, written to `api/internal/apigen/apigen.gen.go`) and sqlc (below).
- The oapi-codegen **strict server is not used**: it decodes request bodies into typed structs before the handler runs, so `{"title": 1}` would become "Malformed JSON" instead of the field issue "Title must be a string" that the axum backend returns. Handlers read the body and call `task.ParseCreate` / `task.ParseUpdate`, which decode it as `map[string]json.RawMessage`. That is also how `PUT` tells an omitted `description` from `null`.
- Responses use hand-written structs in `internal/httpapi/response.go` instead of `apigen.Task`, for the millisecond timestamp format and the `path`-then-`message` key order of issues. Keep them in step with the contract.
- Nuxt: `pnpm generate:api` runs openapi-typescript and writes `web/app/types/api.d.ts`. `web/app/utils/api.ts` wraps it in an `openapi-fetch` client with `baseUrl: '/api'`.
- Generated files are committed. After editing the contract, run both generators in the same change.
- Drift checks: `make generate-check` regenerates in place and fails if `internal/apigen`, `internal/dbgen`, `go.mod`, or `go.sum` differ from Git (or gain untracked files). `pnpm check:api` writes openapi-typescript's output to `node_modules/.cache/api.d.ts` and `diff`s it against `app/types/api.d.ts` (the `web` image has no Git).

## Quality checks

- API (`api/Makefile`): `make check` runs `generate-check`, `lint`, `test`, and `vuln`. Run it in the `test` service (`--entrypoint make`) to include the database tests.
  - `api/.golangci.yml` (golangci-lint v2): the `standard` linters (govet, errcheck, staticcheck, unused, ineffassign) plus bodyclose, errorlint, misspell, nilerr, unconvert, usestdlibvars; gofmt and goimports (local prefix: the module path) as formatters. `make lint` also fails on formatting diffs; `go vet` and `gofmt` need no separate step.
  - `govulncheck` reports known vulnerabilities in reachable code.
- SPA (`web/package.json`): `pnpm check` runs `lint`, `format:check`, `typecheck`, `test`, `check:api`, and `audit`.
  - ESLint: `@nuxt/eslint` generates `.nuxt/eslint.config.mjs` (Vue, TypeScript, Nuxt auto-import globals, created by `nuxt prepare` on install); `eslint.config.mjs` adds `eslint-config-prettier` and ignores the generated `app/types/api.d.ts`.
  - Prettier (`.prettierrc.json`, as in the inertia sandbox): no semicolons, single quotes, width 100, `prettier-plugin-tailwindcss` sorting classes against `app/assets/css/main.css`.
  - `pnpm audit`: `pnpm-workspace.yaml` overrides `glob`, `minimatch`, and `tar` to patched versions (added by `pnpm audit --fix`; they come from Nitro's build tooling and `@vue/test-utils` > `js-beautify`). Remove them when those dependencies update.

## Database

- `api/db/migrations/*.sql`: goose migrations (`-- +goose Up` / `Down`). `make migrate` applies them to `DATABASE_URL`; the `api` service runs it on start. `api/db/migrations.go` embeds them for the tests.
- `tasks`: `id uuid` (`gen_random_uuid()`), `title text`, `description text NULL`, `status` (default `TODO`), `priority` (default `MEDIUM`, no UI), `due_date timestamptz NULL` (no UI), `created_at`, `updated_at`. CHECK constraints mirror the validation limits (title 1–200 characters, description ≤ 2000, status and priority values); index on `created_at DESC`.
- `api/db/queries/tasks.sql`: sqlc queries, generated into `internal/dbgen` (`sqlc.yaml`: pgx/v5, `uuid.UUID`, `time.Time`, pointers for NULL). `UpdateTask` is one statement: `COALESCE` keeps omitted title / status, and `set_description` decides whether `description` (possibly NULL) is written. `updated_at` is set in the query (no trigger).
- `cmd/seed` (`make seed`) inserts the three sample tasks shared with the other sandboxes, one second apart; titles that exist are skipped.

## API structure (`api/`)

- `cmd/api/main.go`: loads config, sets the default `slog` text logger, opens a `pgxpool` (lazy connect), runs `http.Server` with timeouts, and shuts down gracefully on SIGINT / SIGTERM.
- `internal/config`: environment variables.
- `internal/apigen`, `internal/dbgen`: generated code only. Never edit them by hand.
- `internal/task`: the domain, independent of HTTP.
  - `task.go`: `Status` (`TODO` / `IN_PROGRESS` / `DONE`) and `Task`.
  - `input.go`: `ParseCreate` / `ParseUpdate` turn a raw body into `CreateInput` / `UpdateInput`, or return `ErrMalformedJSON` (invalid JSON) or `*ValidationError` with every issue (a non-object body is one issue with an empty path, "Expected an object"). Titles are trimmed and counted in code points (`utf8.RuneCountInString`, like `char_length`); descriptions are kept as sent; unknown keys are ignored; `null` is accepted only for the update's description.
  - `repository.go`: `Repository` over the sqlc queries. A non-UUID ID is `ErrNotFound` before any query, so PostgreSQL never sees it; `pgx.ErrNoRows` and zero deleted rows are `ErrNotFound` too. An empty update returns the task unchanged.
- `internal/httpapi`:
  - `router.go`: `NewHandler(TaskStore)` mounts the generated routes under `/api` on a `http.ServeMux`, adds a catch-all JSON 404 `{"error":"Not Found"}` (also for known paths with an unsupported method, like Hono), and wraps everything in the middlewares.
  - `server.go`: `Server` implements `apigen.ServerInterface` on a `TaskStore` (the repository, or a fake in tests). `PUT` validates the body before looking up the task. `writeFailure` maps errors to 400 / 413 / 404, and anything else to a logged 500 "Internal Server Error".
  - `middleware.go`: request log (one `slog` line per request), panic recovery (500), security headers (`nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'`), and a 1 MiB body limit (413 "Request body too large").
  - `response.go`: response structs, timestamp formatting, and the shared error messages.
- Tests:
  - `internal/task/input_test.go`: parsing and validation (no database).
  - `internal/httpapi/*_test.go`: HTTP tests through `NewHandler` with `httptest`, against PostgreSQL via `internal/testdb` (migrates once with goose, then `TRUNCATE tasks` per test). They mirror `sandbox-swift-axum`'s `tests/tasks.rs`. `failingStore` covers the 500 and panic paths without a database.

## Web structure (`web/`)

- `nuxt.config.ts`: `ssr: false`, Tailwind via `@tailwindcss/vite`, components auto-registered without path prefixes (`<PageContent>`, not `<LayoutPageContent>`), and the `/api` dev proxy. `pnpm generate` builds a static SPA (`.output/public`).
- `app/app.vue`: `<NuxtLayout>` + `<NuxtPage>`, and the title template ("<page> | Task Manager", or "Task Manager" for the list).
- `app/layouts/default.vue`: the sidebar layout, ported from the inertia sandbox's `AppLayout.vue` without the user menu, plus the shared `<ConfirmDialog>` inside the single root element (Nuxt layouts need one root; `vue/no-multiple-template-root`).
- `app/assets/css/main.css`: Tailwind entry and theme tokens (copied from the inertia sandbox).
- `app/utils/` (auto-imported):
  - `api.ts`: the `openapi-fetch` client, `Task` / `TaskStatus` / `ValidationIssue` types from the generated `app/types/api.d.ts`, `ApiError` (message, status, issues), `unwrap()` (result → data or ApiError), and `toApiError()` / `isNotFound()`. `useAsyncData` wraps thrown errors in a `NuxtError` whose `cause` is the original, so code that inspects `error.value` must go through `toApiError()`; `instanceof ApiError` alone fails.
  - `task-api.ts`: `listTasks`, `getTask`, `createTask`, `updateTask`, `deleteTask`. Pages call these, so tests replace them with `mockNuxtImport`.
  - `task.ts`: status labels and options, length limits, `validateTaskForm()` (the API's rules and messages; code points via `[...text].length`), and `descriptionOrNull()`.
  - `confirm.ts`: `requestConfirm()` / `pendingConfirm` for the dialog (named so the auto-import does not shadow `window.confirm`).
  - `ui.ts` (button / field / card class sets), `routes.ts` (client paths).
- `app/components/`: ported from the inertia sandbox with Inertia replaced by `NuxtLink` and props / emits.
  - `layout/`: `PageContent`, `PageHeader`, `BackLink`.
  - `ui/`: `AlertMessage`, `ConfirmDialog` (`<dialog>`), `ErrorMessage` ("An unexpected error occurred. Please try again." + optional Retry), `LoadingState`.
  - `tasks/`: `StatusBadge`, `TaskRow`, `DeleteTaskButton` (asks via `requestConfirm`, then emits `confirm`; the page deletes), `TaskNotFound`, `TaskForm`.
  - `TaskForm` validates on the client, then awaits the page's `save(values)`. An `ApiError` with issues (400) goes to the fields (`aria-invalid` / `aria-describedby`); any other error shows the alert above the form. `novalidate` lets these messages replace the browser's bubbles.
- `app/pages/`:
  - `index.vue`: list (newest first), empty state, delete from a row (a 404 just refreshes), error with Retry (`refresh()`).
  - `tasks/new.vue`: creates (a blank description is omitted, so it is stored as null), then goes to the task.
  - `tasks/[id]/index.vue`: detail, delete (then the list), "Task not found." for a 404, error with Retry otherwise.
  - `tasks/[id]/edit.vue`: edit form (a blank description is sent as null). A 404 while loading or saving shows "Task not found.".
  - Data loads with `useAsyncData` without `await`, so pages render at once with `LoadingState`.
- `app/error.vue`: Nuxt's error page. 404 (unknown route) is "Page not found" without the sidebar; other errors show the sidebar layout and a Retry that reloads the page.
- Tests (`test/`, Vitest with `@nuxt/test-utils` in the `nuxt` environment on happy-dom, so auto-imports work):
  - `utils/`: validation, `unwrap`, `isNotFound` (including the wrapped `NuxtError`).
  - `components/`: `StatusBadge`, `TaskForm` (client validation, API issues, other errors), `DeleteTaskButton` with `ConfirmDialog`. happy-dom has no modal `<dialog>`, so tests resolve `pendingConfirm` directly.
  - `pages/`: list and detail pages with `mockNuxtImport` for the task API calls; `clearNuxtData()` between tests.
