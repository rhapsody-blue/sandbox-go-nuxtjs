<script setup lang="ts">
defineProps<{ title: string; subtitle: string }>()
</script>

<template>
  <div class="mb-5">
    <div class="mb-2 text-[10px] font-bold tracking-[1.25px] text-muted-foreground">
      TASK DETAILS
    </div>
    <h1 class="mb-1.5 text-[28px] font-bold tracking-tight text-foreground max-md:text-2xl">
      {{ title }}
    </h1>
    <p class="m-0 text-xs text-muted-foreground">{{ subtitle }}</p>
  </div>
</template>
