import type { components } from '~/types/api'

// Task API calls. Each resolves with the response data or throws ApiError.

type CreateTask = components['schemas']['CreateTask']
type UpdateTask = components['schemas']['UpdateTask']

export async function listTasks(): Promise<Task[]> {
  return unwrap(await api.GET('/tasks'))
}

export async function getTask(id: string): Promise<Task> {
  return unwrap(await api.GET('/tasks/{id}', { params: { path: { id } } }))
}

export async function createTask(body: CreateTask): Promise<Task> {
  return unwrap(await api.POST('/tasks', { body }))
}

export async function updateTask(id: string, body: UpdateTask): Promise<Task> {
  return unwrap(await api.PUT('/tasks/{id}', { params: { path: { id } }, body }))
}

export async function deleteTask(id: string): Promise<void> {
  unwrap(await api.DELETE('/tasks/{id}', { params: { path: { id } } }))
}
