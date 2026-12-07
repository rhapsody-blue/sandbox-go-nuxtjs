<script setup lang="ts">
import { Trash } from '@lucide/vue'

// `icon`: the list row's trash button. `button`: "Delete" on the detail page.
// Asks for confirmation, then emits `confirm`; the page performs the delete.
const props = withDefaults(
  defineProps<{
    task: Pick<Task, 'id' | 'title'>
    variant?: 'icon' | 'button'
    disabled?: boolean
  }>(),
  { variant: 'button', disabled: false },
)
const emit = defineEmits<{ confirm: [] }>()

async function onClick() {
  const confirmed = await requestConfirm({
    message: `Delete “${props.task.title}”? This action cannot be undone.`,
  })
  if (confirmed) emit('confirm')
}
</script>

<template>
  <button
    v-if="variant === 'icon'"
    type="button"
    :class="buttonClasses({ variant: 'ghost', size: 'icon' })"
    :aria-label="`Delete ${task.title}`"
    :disabled="disabled"
    @click="onClick"
  >
    <Trash :size="16" aria-hidden="true" />
  </button>
  <button
    v-else
    type="button"
    :class="buttonClasses({ variant: 'destructiveOutline' })"
    :aria-label="`Delete ${task.title}`"
    :disabled="disabled"
    @click="onClick"
  >
    <Trash :size="16" aria-hidden="true" /> Delete
  </button>
</template>
