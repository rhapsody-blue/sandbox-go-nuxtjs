// Task constants and client-side validation. The rules and messages match the
// Go API (api/internal/task/input.go), which validates again.

export const TITLE_MAX_LENGTH = 200
export const DESCRIPTION_MAX_LENGTH = 2000

export const STATUS_LABELS: Record<TaskStatus, string> = {
  TODO: 'To do',
  IN_PROGRESS: 'In progress',
  DONE: 'Done',
}

export const STATUS_OPTIONS = (Object.keys(STATUS_LABELS) as TaskStatus[]).map((value) => ({
  value,
  label: STATUS_LABELS[value],
}))

export type TaskFormValues = { title: string; description: string; status?: TaskStatus }

// Code points, like the API (utf8.RuneCountInString) and PostgreSQL's char_length.
const characterCount = (text: string) => [...text].length

/** Returns the issues of the form values, in the API's ValidationIssue shape. */
export function validateTaskForm(values: TaskFormValues): ValidationIssue[] {
  const issues: ValidationIssue[] = []
  const title = values.title.trim()
  if (title === '') {
    issues.push({ path: 'title', message: 'Title is required' })
  } else if (characterCount(title) > TITLE_MAX_LENGTH) {
    issues.push({
      path: 'title',
      message: `Title must be ${TITLE_MAX_LENGTH} characters or fewer`,
    })
  }
  if (characterCount(values.description) > DESCRIPTION_MAX_LENGTH) {
    issues.push({
      path: 'description',
      message: `Description must be ${DESCRIPTION_MAX_LENGTH} characters or fewer`,
    })
  }
  return issues
}

/**
 * The description to send: null when the field is blank, so the task shows
 * "No description has been added." (like the Rails sandboxes), else the text
 * as typed.
 */
export function descriptionOrNull(description: string): string | null {
  return description.trim() === '' ? null : description
}
