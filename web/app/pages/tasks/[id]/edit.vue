<script setup lang="ts">
const id = useRoute().params.id as string
const { data: task, error, status, refresh } = useAsyncData(`task:${id}:edit`, () => getTask(id))
// Also set when the task disappears between loading and saving.
const deletedWhileEditing = ref(false)
const notFound = computed(() => deletedWhileEditing.value || isNotFound(error.value))

useHead({
  title: () =>
    notFound.value ? 'Task not found' : error.value && !task.value ? 'Error' : 'Edit task',
})

async function save(values: TaskFormValues) {
  try {
    await updateTask(id, {
      title: values.title,
      description: descriptionOrNull(values.description),
      status: values.status,
    })
  } catch (error) {
    if (!isNotFound(error)) throw error
    deletedWhileEditing.value = true
    return
  }
  await navigateTo(taskPath(id))
}
</script>

<template>
  <TaskNotFound v-if="notFound" />
  <PageContent v-else narrow>
    <BackLink :to="taskPath(id)" label="Back to task" />
    <PageHeader title="Edit task" subtitle="Make changes to keep things up to date." />

    <ErrorMessage
      v-if="error && !task"
      retryable
      :retrying="status === 'pending'"
      @retry="refresh()"
    />
    <div v-else :class="cardClasses('rounded-xl p-6 max-md:p-4')">
      <LoadingState v-if="!task">Loading task…</LoadingState>
      <TaskForm
        v-else
        :task="task"
        submit-label="Save changes"
        :cancel-to="taskPath(id)"
        :save="save"
      />
    </div>
  </PageContent>
</template>
