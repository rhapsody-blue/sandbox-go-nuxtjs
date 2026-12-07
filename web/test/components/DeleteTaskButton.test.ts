import { flushPromises } from '@vue/test-utils'
import { mountSuspended } from '@nuxt/test-utils/runtime'
import { afterEach, describe, expect, it } from 'vitest'
import { defineComponent, h } from 'vue'
import ConfirmDialog from '~/components/ui/ConfirmDialog.vue'
import DeleteTaskButton from '~/components/tasks/DeleteTaskButton.vue'
import { buildTask } from '../fixtures'

// happy-dom does not implement <dialog>'s modal behavior, so the test drives
// the shared request (utils/confirm.ts) the way the dialog's close event does.
const Harness = defineComponent({
  emits: ['confirm'],
  setup(_, { emit }) {
    return () => [
      h(DeleteTaskButton, {
        task: buildTask({ title: 'Old task' }),
        onConfirm: () => emit('confirm'),
      }),
      h(ConfirmDialog),
    ]
  },
})

afterEach(() => {
  pendingConfirm.value?.resolve(false)
  pendingConfirm.value = null
})

describe('DeleteTaskButton', () => {
  it('asks for confirmation with the task title', async () => {
    const wrapper = await mountSuspended(Harness)

    await wrapper.find('button[aria-label="Delete Old task"]').trigger('click')

    expect(wrapper.find('#confirm-dialog-title').text()).toBe('Delete task?')
    expect(wrapper.find('#confirm-dialog-message').text()).toBe(
      'Delete “Old task”? This action cannot be undone.',
    )
  })

  it('emits confirm only when the deletion is confirmed', async () => {
    const wrapper = await mountSuspended(Harness)
    const button = wrapper.find('button[aria-label="Delete Old task"]')

    await button.trigger('click')
    pendingConfirm.value!.resolve(false)
    await flushPromises()
    expect(wrapper.emitted('confirm')).toBeUndefined()

    await button.trigger('click')
    pendingConfirm.value!.resolve(true)
    await flushPromises()
    expect(wrapper.emitted('confirm')).toHaveLength(1)
  })
})
