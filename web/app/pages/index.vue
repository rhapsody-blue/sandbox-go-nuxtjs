<script setup lang="ts">
// Phase 0 placeholder: shows that the SPA reaches the Go API through the dev
// proxy. Phase 2 replaces it with the task list.
const { data: health, error } = await useAsyncData('health', async () => {
  const { data, error } = await api.GET('/health')
  if (error) throw new Error('Health check failed')
  return data
})
</script>

<template>
  <PageContent>
    <div class="mb-6">
      <h1 class="mb-1 text-2xl font-bold text-foreground">Tasks</h1>
      <p class="m-0 text-sm text-muted-foreground">Create and manage your tasks.</p>
    </div>
    <p :class="cardClasses('rounded-lg p-5 text-muted-foreground')">
      API status:
      <strong class="text-foreground">{{ error ? 'unreachable' : (health?.status ?? '…') }}</strong>
    </p>
  </PageContent>
</template>
