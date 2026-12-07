<script setup lang="ts">
// "An unexpected error occurred" alert with an optional Retry button, like
// sandbox-rails-vuejs-inertia's Errors/Error page and the Hono SPA's ErrorMessage.
defineProps<{ retryable?: boolean; retrying?: boolean }>()
const emit = defineEmits<{ retry: [] }>()
</script>

<template>
  <AlertMessage>
    <div class="flex flex-wrap items-center justify-between gap-3">
      <span><slot>An unexpected error occurred. Please try again.</slot></span>
      <button
        v-if="retryable"
        type="button"
        :class="buttonClasses({ variant: 'outline', size: 'form' })"
        :disabled="retrying"
        @click="emit('retry')"
      >
        {{ retrying ? 'Retrying…' : 'Retry' }}
      </button>
    </div>
  </AlertMessage>
</template>
