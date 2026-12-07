# CLAUDE.md

@AGENTS.md

## Claude Code specific notes

- Run commands through Docker Compose, never with a host Go or Node.js toolchain:
  - Go: `docker compose run --rm --no-deps api <command>` (e.g. `make generate`, `make lint`, `make check`). Commands that need the development database (`make migrate`, `make seed`) run without `--no-deps`.
  - Go tests against PostgreSQL: `docker compose --profile test run --rm test [go test args]`; the full API check with them: `docker compose --profile test run --rm --entrypoint make test check`.
  - Nuxt: `docker compose run --rm --no-deps web <command>` (e.g. `pnpm check`, `pnpm lint:fix`, `pnpm format`, `pnpm generate:api`, `pnpm add ...`).
- After editing `openapi/openapi.yaml`, run `make generate` in `api` and `pnpm generate:api` in `web`, and commit the generated files. After editing SQL queries or migrations, run `make generate` (sqlc).
- After API changes, run `make lint-fix`, then `make check` in the `test` service (drift check, lint, tests with the test database, govulncheck).
- After SPA changes, run `pnpm format` and then `pnpm check` in the `web` container, and check the screens in the browser (http://localhost:3006) for anything the component tests cannot see, such as the `<dialog>`.
- Shared Claude Code settings live in `.claude/settings.json`; personal overrides go in `.claude/settings.local.json` (git-ignored).
