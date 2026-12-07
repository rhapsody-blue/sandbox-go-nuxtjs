import { flushPromises } from '@vue/test-utils'
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import TaskDetailPage from '~/pages/tasks/[id]/index.vue'
import { buildTask } from '../fixtures'

const { getTaskMock } = vi.hoisted(() => ({ getTaskMock: vi.fn() }))
mockNuxtImport('getTask', () => getTaskMock)

const id = '00000000-0000-4000-8000-000000000001'

beforeEach(() => {
  getTaskMock.mockReset()
  clearNuxtData()
})

async function mountPage() {
  const wrapper = await mountSuspended(TaskDetailPage, { route: `/tasks/${id}` })
  await flushPromises()
  return wrapper
}

describe('task detail page', () => {
  it('shows the task, or a placeholder for a missing description', async () => {
    getTaskMock.mockResolvedValue(buildTask({ title: 'Write specs', status: 'DONE' }))
    const wrapper = await mountPage()

    expect(getTaskMock).toHaveBeenCalledWith(id)
    expect(wrapper.find('h1').text()).toBe('Write specs')
    expect(wrapper.text()).toContain('Done')
    expect(wrapper.text()).toContain('No description has been added.')
    expect(wrapper.find(`a[href="/tasks/${id}/edit"]`).text()).toBe('Edit task')
  })

  it('shows "Task not found." for a 404', async () => {
    getTaskMock.mockRejectedValue(new ApiError('Task not found', 404))
    const wrapper = await mountPage()

    expect(wrapper.find('[role=alert]').text()).toBe('Task not found.')
    expect(wrapper.text()).not.toContain('Retry')
  })

  it('offers Retry for other errors', async () => {
    getTaskMock.mockRejectedValue(new TypeError('Failed to fetch'))
    const wrapper = await mountPage()

    expect(wrapper.text()).toContain('An unexpected error occurred. Please try again.')
    expect(wrapper.find('button').text()).toBe('Retry')
  })
})
