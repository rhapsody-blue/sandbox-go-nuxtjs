<script setup lang="ts">
// Page titles read "<page> | Task Manager", or just "Task Manager" for the list.
useHead({
  titleTemplate: (title) => (title ? `${title} | Task Manager` : 'Task Manager'),
})
</script>

<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>
