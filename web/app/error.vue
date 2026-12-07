<script setup lang="ts">
import { ListTodo } from '@lucide/vue'
import type { NuxtError } from '#app'

// Nuxt's error page: unknown routes (404, without the sidebar, like
// sandbox-rails-vuejs-inertia's Errors/NotFound) and unexpected client errors
// (inside the sidebar layout, with Retry).
const props = defineProps<{ error: NuxtError }>()
const notFound = computed(() => props.error.statusCode === 404)

useHead({
  title: () => (notFound.value ? 'Page not found' : 'Error'),
  titleTemplate: (title) => (title ? `${title} | Task Manager` : 'Task Manager'),
})

// A full page load, so a stale client cannot repeat the failure.
function retry() {
  window.location.reload()
}
</script>

<template>
  <section
    v-if="notFound"
    class="flex min-h-[50vh] flex-col items-center justify-center px-6 text-center"
  >
    <div class="mb-3 grid size-[46px] place-items-center rounded-2xl bg-violet-50 text-violet-600">
      <ListTodo :size="22" aria-hidden="true" />
    </div>
    <h1 class="mb-2 text-2xl font-bold">Page not found</h1>
    <p class="mb-4 text-xs text-muted-foreground">
      We couldn’t find the page you were looking for.
    </p>
    <button
      type="button"
      :class="buttonClasses({ size: 'form' })"
      @click="clearError({ redirect: tasksPath() })"
    >
      Return to tasks
    </button>
  </section>
  <NuxtLayout v-else>
    <PageContent>
      <ErrorMessage retryable @retry="retry" />
    </PageContent>
  </NuxtLayout>
</template>
