import { flushPromises } from '@vue/test-utils'
import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import IndexPage from '~/pages/index.vue'
import { buildTask } from '../fixtures'

const { listTasksMock, deleteTaskMock } = vi.hoisted(() => ({
  listTasksMock: vi.fn(),
  deleteTaskMock: vi.fn(),
}))
mockNuxtImport('listTasks', () => listTasksMock)
mockNuxtImport('deleteTask', () => deleteTaskMock)

beforeEach(() => {
  listTasksMock.mockReset()
  deleteTaskMock.mockReset()
  clearNuxtData()
})

async function mountPage() {
  const wrapper = await mountSuspended(IndexPage)
  await flushPromises()
  return wrapper
}

describe('task list page', () => {
  it('shows the empty state', async () => {
    listTasksMock.mockResolvedValue([])
    const wrapper = await mountPage()

    expect(wrapper.text()).toContain('No tasks yet')
    expect(wrapper.find('a[href="/tasks/new"]').exists()).toBe(true)
  })

  it('lists tasks with their status and description', async () => {
    listTasksMock.mockResolvedValue([
      buildTask({ id: 'a', title: 'Newest', description: 'Details', status: 'IN_PROGRESS' }),
      buildTask({ id: 'b', title: 'Oldest' }),
    ])
    const wrapper = await mountPage()

    const rows = wrapper.findAll('#tasks tr')
    expect(rows.map((row) => row.find('strong').text())).toEqual(['Newest', 'Oldest'])
    expect(rows[0]!.text()).toContain('Details')
    expect(rows[0]!.text()).toContain('In progress')
    expect(rows[0]!.find('a').attributes('href')).toBe('/tasks/a')
  })

  it('shows an error with Retry and loads again', async () => {
    listTasksMock.mockRejectedValueOnce(new ApiError('Internal Server Error', 500))
    listTasksMock.mockResolvedValueOnce([buildTask({ title: 'Back again' })])
    const wrapper = await mountPage()

    expect(wrapper.text()).toContain('An unexpected error occurred. Please try again.')
    await wrapper.find('button').trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('Back again')
  })

  it('deletes a confirmed task and reloads the list', async () => {
    listTasksMock.mockResolvedValueOnce([buildTask({ id: 'a', title: 'Remove me' })])
    listTasksMock.mockResolvedValueOnce([])
    deleteTaskMock.mockResolvedValue(undefined)
    const wrapper = await mountPage()

    await wrapper.find('button[aria-label="Delete Remove me"]').trigger('click')
    pendingConfirm.value!.resolve(true)
    await flushPromises()

    expect(deleteTaskMock).toHaveBeenCalledWith('a')
    expect(wrapper.text()).toContain('No tasks yet')
  })
})
