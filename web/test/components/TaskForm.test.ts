import { flushPromises } from '@vue/test-utils'
import { mountSuspended } from '@nuxt/test-utils/runtime'
import { describe, expect, it, vi } from 'vitest'
import TaskForm from '~/components/tasks/TaskForm.vue'
import { buildTask } from '../fixtures'

function mountForm(props: Partial<InstanceType<typeof TaskForm>['$props']> = {}) {
  return mountSuspended(TaskForm, {
    props: { submitLabel: 'Create task', cancelTo: '/', save: vi.fn(), ...props },
  })
}

describe('TaskForm', () => {
  it('hides the status select when creating a task', async () => {
    const wrapper = await mountForm()

    expect(wrapper.find('#task_status').exists()).toBe(false)
    expect(wrapper.find('button[type=submit]').text()).toBe('Create task')
  })

  it('shows the status select filled with the task when editing', async () => {
    const wrapper = await mountForm({ task: buildTask(), submitLabel: 'Save changes' })

    expect((wrapper.find('#task_title').element as HTMLInputElement).value).toBe('Write specs')
    const select = wrapper.find('#task_status').element as HTMLSelectElement
    expect(select.value).toBe('TODO')
    expect([...select.options].map((option) => option.text)).toEqual([
      'To do',
      'In progress',
      'Done',
    ])
  })

  it('validates on the client and links the field to its message without saving', async () => {
    const save = vi.fn()
    const wrapper = await mountForm({ save })

    await wrapper.find('#task_title').setValue('   ')
    await wrapper.find('form').trigger('submit')

    expect(save).not.toHaveBeenCalled()
    const input = wrapper.find('#task_title')
    expect(input.attributes('aria-invalid')).toBe('true')
    expect(input.attributes('aria-describedby')).toBe('task_title_error')
    expect(wrapper.find('#task_title_error').text()).toBe('Title is required')
  })

  it('passes the values to save', async () => {
    const save = vi.fn().mockResolvedValue(undefined)
    const wrapper = await mountForm({ task: buildTask(), save })

    await wrapper.find('#task_title').setValue('Renamed')
    await wrapper.find('#task_description').setValue('Details')
    await wrapper.find('#task_status').setValue('DONE')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(save).toHaveBeenCalledWith({ title: 'Renamed', description: 'Details', status: 'DONE' })
  })

  it('shows the issues of an API validation error on the fields', async () => {
    const save = vi
      .fn()
      .mockRejectedValue(
        new ApiError('Request validation failed', 400, [
          { path: 'status', message: 'Status must be one of TODO, IN_PROGRESS, DONE' },
        ]),
      )
    const wrapper = await mountForm({ task: buildTask(), save })

    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(wrapper.find('#task_status_error').text()).toBe(
      'Status must be one of TODO, IN_PROGRESS, DONE',
    )
    expect(wrapper.find('[role=alert]').exists()).toBe(false)
  })

  it('shows an alert for other errors and re-enables the submit button', async () => {
    const save = vi.fn().mockRejectedValue(new TypeError('Failed to fetch'))
    const wrapper = await mountForm({ save })

    await wrapper.find('#task_title').setValue('A')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(wrapper.find('[role=alert]').text()).toContain('An unexpected error occurred')
    expect(wrapper.find('button[type=submit]').attributes('disabled')).toBeUndefined()
  })
})
