import { describe, expect, it } from 'vitest'

describe('validateTaskForm', () => {
  it('accepts a trimmed title of up to 200 characters and an empty description', () => {
    expect(validateTaskForm({ title: ` ${'あ'.repeat(200)} `, description: '' })).toEqual([])
  })

  it('requires a non-blank title', () => {
    expect(validateTaskForm({ title: '  \t ', description: '' })).toEqual([
      { path: 'title', message: 'Title is required' },
    ])
  })

  it('reports every issue with the API messages', () => {
    expect(validateTaskForm({ title: 'a'.repeat(201), description: 'x'.repeat(2001) })).toEqual([
      { path: 'title', message: 'Title must be 200 characters or fewer' },
      { path: 'description', message: 'Description must be 2000 characters or fewer' },
    ])
  })

  it('counts characters, not UTF-16 code units', () => {
    // Each emoji is two UTF-16 code units but one character for the API.
    expect(validateTaskForm({ title: '😀'.repeat(200), description: '' })).toEqual([])
  })
})

describe('descriptionOrNull', () => {
  it('turns a blank description into null and keeps other text as typed', () => {
    expect(descriptionOrNull('')).toBeNull()
    expect(descriptionOrNull('  \n ')).toBeNull()
    expect(descriptionOrNull(' keep me ')).toBe(' keep me ')
  })
})

describe('STATUS_OPTIONS', () => {
  it('lists the statuses with their labels in order', () => {
    expect(STATUS_OPTIONS).toEqual([
      { value: 'TODO', label: 'To do' },
      { value: 'IN_PROGRESS', label: 'In progress' },
      { value: 'DONE', label: 'Done' },
    ])
  })
})
