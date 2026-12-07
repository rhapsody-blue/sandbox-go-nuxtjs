<script setup lang="ts">
// Page container: the wide variant for lists, the narrow one for forms and details.
defineProps<{ narrow?: boolean }>()
</script>

<template>
  <section
    :class="[
      'mx-auto w-full pt-10 pb-6 max-md:px-4 max-md:pt-7',
      narrow ? 'max-w-[870px] px-6' : 'max-w-[1120px] px-6 md:px-[42px]',
    ]"
  >
    <slot />
  </section>
</template>
