<script setup lang="ts">
import { CircleAlert } from '@lucide/vue'
</script>

<template>
  <div
    role="alert"
    class="grid w-full grid-cols-[auto_1fr] items-start gap-x-2 rounded-lg border bg-card px-2.5 py-2 text-left text-sm text-destructive"
  >
    <CircleAlert :size="16" class="translate-y-0.5" aria-hidden="true" />
    <div class="text-destructive/90"><slot /></div>
  </div>
</template>
