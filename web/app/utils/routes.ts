// Client-side paths, the same URLs as the other sandboxes.
export const tasksPath = () => '/'
export const newTaskPath = () => '/tasks/new'
export const taskPath = (id: string) => `/tasks/${id}`
export const editTaskPath = (id: string) => `/tasks/${id}/edit`
