# CLAUDE.md

@AGENTS.md

## Claude Code specific notes

- Run commands through Docker Compose, never with a host Go or Node.js toolchain:
  - Go: `docker compose run --rm --no-deps api <command>` (e.g. `make generate`, `make check`, `gofmt -l .`).
  - Go tests against PostgreSQL: `docker compose --profile test run --rm test [go test args]`.
  - Nuxt: `docker compose run --rm --no-deps web <command>` (e.g. `pnpm generate:api`, `pnpm exec nuxi typecheck`, `pnpm add ...`).
- After editing `openapi/openapi.yaml`, run `make generate` in `api` and `pnpm generate:api` in `web`, and commit the generated files.
- Shared Claude Code settings live in `.claude/settings.json`; personal overrides go in `.claude/settings.local.json` (git-ignored).
