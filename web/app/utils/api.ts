import createClient from 'openapi-fetch'
import type { components, paths } from '~/types/api'

// Typed client for the Go API. Paths and types come from openapi/openapi.yaml
// (`pnpm generate:api`); the base URL matches the contract's `servers.url`.
export const api = createClient<paths>({ baseUrl: '/api' })

export type Task = components['schemas']['Task']
export type TaskStatus = components['schemas']['TaskStatus']
export type ValidationIssue = components['schemas']['ValidationIssue']

/** An error response from the API, with the validation issues of a 400. */
export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly issues: readonly ValidationIssue[] = [],
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

/**
 * The ApiError behind `error`: the error itself, or the `cause` of the
 * NuxtError that useAsyncData wraps thrown errors in.
 */
export function toApiError(error: unknown): ApiError | undefined {
  if (error instanceof ApiError) return error
  const cause = (error as { cause?: unknown } | null | undefined)?.cause
  return cause instanceof ApiError ? cause : undefined
}

export function isNotFound(error: unknown): boolean {
  return toApiError(error)?.status === 404
}

type ErrorBody = { error?: string; issues?: ValidationIssue[] }

/**
 * Returns the data of a successful openapi-fetch result, or throws an
 * ApiError built from the error body. Network failures reject earlier with
 * fetch's TypeError.
 */
export function unwrap<T>(result: { data?: T; error?: unknown; response: Response }): T {
  if (result.error !== undefined || !result.response.ok) {
    const body = (result.error ?? {}) as ErrorBody
    throw new ApiError(
      body.error ?? result.response.statusText,
      result.response.status,
      body.issues ?? [],
    )
  }
  return result.data as T
}
