<script setup lang="ts">
defineProps<{ status: TaskStatus }>()

const COLORS: Record<TaskStatus, string> = {
  TODO: 'bg-secondary text-secondary-foreground',
  IN_PROGRESS: 'bg-orange-50 text-orange-700',
  DONE: 'bg-emerald-50 text-emerald-700',
}
</script>

<template>
  <span
    :class="[
      'inline-flex h-5 w-fit shrink-0 items-center justify-center rounded-4xl px-2 py-1 text-[10px] font-medium whitespace-nowrap',
      COLORS[status],
    ]"
    >{{ STATUS_LABELS[status] }}</span
  >
</template>
