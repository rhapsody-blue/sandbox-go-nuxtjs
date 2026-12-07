<script setup lang="ts">
const id = useRoute().params.id as string
const { data: task, error, status, refresh } = useAsyncData(`task:${id}`, () => getTask(id))
const notFound = computed(() => isNotFound(error.value))
const deleting = ref(false)
const deleteFailed = ref(false)

useHead({
  title: () =>
    task.value ? task.value.title : notFound.value ? 'Task not found' : error.value ? 'Error' : '',
})

async function remove() {
  deleting.value = true
  deleteFailed.value = false
  try {
    await deleteTask(id)
    await navigateTo(tasksPath())
  } catch (error) {
    if (isNotFound(error)) await navigateTo(tasksPath())
    else deleteFailed.value = true
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <TaskNotFound v-if="notFound" />
  <PageContent v-else narrow>
    <BackLink :to="tasksPath()" label="Back to tasks" />

    <ErrorMessage
      v-if="error && !task"
      retryable
      :retrying="status === 'pending'"
      @retry="refresh()"
    />
    <LoadingState v-else-if="!task">Loading task…</LoadingState>
    <div v-else :class="cardClasses('rounded-xl p-7 max-md:p-5')">
      <ErrorMessage v-if="deleteFailed" class="mb-5">
        The task could not be deleted. Please try again.
      </ErrorMessage>
      <div class="mb-5 flex items-center gap-3">
        <StatusBadge :status="task.status" />
      </div>
      <h1
        class="mb-3 text-[28px] font-bold tracking-tight break-words text-foreground max-md:text-2xl"
      >
        {{ task.title }}
      </h1>
      <p class="mb-6 min-h-10 text-sm leading-relaxed whitespace-pre-wrap text-muted-foreground">
        {{ task.description ?? 'No description has been added.' }}
      </p>
      <div class="flex justify-end gap-2 border-t pt-5">
        <DeleteTaskButton :task="task" :disabled="deleting" @confirm="remove" />
        <NuxtLink :to="editTaskPath(task.id)" :class="buttonClasses()">Edit task</NuxtLink>
      </div>
    </div>
  </PageContent>
</template>
