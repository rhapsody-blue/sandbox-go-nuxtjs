import createClient from 'openapi-fetch'
import type { components, paths } from '~/types/api'

// Typed client for the Go API. Paths and types come from openapi/openapi.yaml
// (`pnpm generate:api`); the base URL matches the contract's `servers.url`.
export const api = createClient<paths>({ baseUrl: '/api' })

export type Task = components['schemas']['Task']
export type TaskStatus = components['schemas']['TaskStatus']
