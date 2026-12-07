import { mountSuspended } from '@nuxt/test-utils/runtime'
import { describe, expect, it } from 'vitest'
import StatusBadge from '~/components/tasks/StatusBadge.vue'

describe('StatusBadge', () => {
  it('shows the label with the color of its status', async () => {
    const wrapper = await mountSuspended(StatusBadge, { props: { status: 'IN_PROGRESS' } })

    expect(wrapper.text()).toBe('In progress')
    expect(wrapper.classes()).toContain('text-orange-700')
  })

  it('uses a different color for done tasks', async () => {
    const wrapper = await mountSuspended(StatusBadge, { props: { status: 'DONE' } })

    expect(wrapper.text()).toBe('Done')
    expect(wrapper.classes()).toContain('text-emerald-700')
  })
})
