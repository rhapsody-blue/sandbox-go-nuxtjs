import { describe, expect, it } from 'vitest'

const response = (status: number) => new Response(null, { status })

describe('unwrap', () => {
  it('returns the data of a successful result', () => {
    expect(unwrap({ data: { status: 'ok' }, response: response(200) })).toEqual({ status: 'ok' })
  })

  it('throws an ApiError with the message, status, and issues of an error body', () => {
    const issues = [{ path: 'title', message: 'Title is required' }]
    let thrown: unknown
    try {
      unwrap({ error: { error: 'Request validation failed', issues }, response: response(400) })
    } catch (error) {
      thrown = error
    }
    expect(thrown).toBeInstanceOf(ApiError)
    expect(thrown).toMatchObject({ message: 'Request validation failed', status: 400, issues })
  })
})

describe('isNotFound', () => {
  it('recognizes a 404 ApiError directly or as the cause of a wrapped error', () => {
    const notFound = new ApiError('Task not found', 404)
    expect(isNotFound(notFound)).toBe(true)
    expect(isNotFound(createError({ message: 'wrapped', cause: notFound }))).toBe(true)
    expect(isNotFound(new ApiError('Internal Server Error', 500))).toBe(false)
    expect(isNotFound(new TypeError('Failed to fetch'))).toBe(false)
    expect(isNotFound(undefined)).toBe(false)
  })
})
