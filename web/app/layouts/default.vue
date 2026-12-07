<script setup lang="ts">
import { Check, ListTodo } from '@lucide/vue'

// Sidebar layout, ported from sandbox-rails-vuejs-inertia (layouts/AppLayout.vue)
// without the user menu (this sandbox has no authentication). The shared
// confirmation dialog stays mounted across page visits.
</script>

<template>
  <div class="min-h-screen">
    <aside
      class="relative border-b bg-sidebar px-4 py-3 md:fixed md:inset-y-0 md:left-0 md:w-56 md:border-r md:border-b-0 md:p-5"
    >
      <NuxtLink
        :to="tasksPath()"
        class="inline-flex items-center gap-2.5 text-lg font-bold tracking-tight text-foreground"
      >
        <span class="grid size-7 place-items-center rounded-lg bg-brand text-brand-foreground">
          <Check :size="18" :stroke-width="3" aria-hidden="true" />
        </span>
        <span>Task Manager</span>
      </NuxtLink>

      <nav class="mt-8 max-md:absolute max-md:top-2.5 max-md:right-4 max-md:mt-0">
        <NuxtLink
          :to="tasksPath()"
          class="inline-flex items-center gap-2 rounded-md px-2.5 py-2 text-sm font-medium text-secondary-foreground hover:bg-secondary"
        >
          <ListTodo :size="17" aria-hidden="true" />
          Tasks
        </NuxtLink>
      </nav>
    </aside>
    <main class="min-h-screen md:ml-56">
      <slot />
    </main>

    <ConfirmDialog />
  </div>
</template>
