<script setup lang="ts">
import { ListTodo, Plus } from '@lucide/vue'

useHead({ title: '' })

const { data: tasks, error, status, refresh } = useAsyncData('tasks', listTasks)
const deletingId = ref<string | null>(null)
const deleteFailed = ref(false)

async function remove(task: Task) {
  deletingId.value = task.id
  deleteFailed.value = false
  try {
    await deleteTask(task.id)
  } catch (error) {
    // Already gone (e.g. deleted in another tab): just refresh the list.
    if (!isNotFound(error)) deleteFailed.value = true
  } finally {
    deletingId.value = null
  }
  await refresh()
}
</script>

<template>
  <PageContent>
    <div class="mb-6 flex items-center justify-between gap-4">
      <div>
        <h1 class="mb-1 text-2xl font-bold text-foreground">Tasks</h1>
        <p class="m-0 text-sm text-muted-foreground">Create and manage your tasks.</p>
      </div>
      <NuxtLink :to="newTaskPath()" :class="buttonClasses()">
        <Plus :size="17" aria-hidden="true" />
        New task
      </NuxtLink>
    </div>

    <ErrorMessage v-if="deleteFailed" class="mb-4">
      The task could not be deleted. Please try again.
    </ErrorMessage>

    <ErrorMessage
      v-if="error && !tasks"
      retryable
      :retrying="status === 'pending'"
      @retry="refresh()"
    />
    <div v-else :class="cardClasses('rounded-lg')">
      <LoadingState v-if="!tasks">Loading tasks…</LoadingState>
      <div v-else-if="tasks.length > 0" class="relative w-full overflow-x-auto">
        <table class="w-full text-sm">
          <thead>
            <tr class="border-b bg-muted/30">
              <th
                class="h-10 py-0 pr-2 pl-5 text-left align-middle font-medium whitespace-nowrap text-foreground"
              >
                Task
              </th>
              <th
                class="h-10 px-2 text-left align-middle font-medium whitespace-nowrap text-foreground"
              >
                Status
              </th>
              <th class="h-10 py-0 pr-4 pl-2 text-right align-middle">
                <span class="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody id="tasks" class="[&_tr:last-child]:border-0">
            <TaskRow
              v-for="task in tasks"
              :key="task.id"
              :task="task"
              :deleting="deletingId === task.id"
              @delete="remove(task)"
            />
          </tbody>
        </table>
      </div>
      <div v-else class="flex min-h-56 flex-col items-center justify-center p-8 text-center">
        <ListTodo :size="32" class="mb-3 text-muted-foreground" aria-hidden="true" />
        <h2 class="mb-1 text-base font-semibold">No tasks yet</h2>
        <p class="mb-4 text-sm text-muted-foreground">Create a task to get started.</p>
        <NuxtLink :to="newTaskPath()" :class="buttonClasses({ variant: 'outline' })"
          >Create task</NuxtLink
        >
      </div>
    </div>
  </PageContent>
</template>
