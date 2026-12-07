<script setup lang="ts">
useHead({ title: 'New task' })

async function save(values: TaskFormValues) {
  // createTask does not accept null; an omitted description is stored as null.
  const description = descriptionOrNull(values.description) ?? undefined
  const task = await createTask({ title: values.title, description })
  await navigateTo(taskPath(task.id))
}
</script>

<template>
  <PageContent narrow>
    <BackLink :to="tasksPath()" label="Back to tasks" />
    <PageHeader title="Create a task" subtitle="Write it down, then make it happen." />

    <div :class="cardClasses('rounded-xl p-6 max-md:p-4')">
      <TaskForm submit-label="Create task" :cancel-to="tasksPath()" :save="save" />
    </div>
  </PageContent>
</template>
