<script setup lang="ts">
import { Check, ChevronDown } from '@lucide/vue'

// Shared by the new and edit pages, ported from sandbox-rails-vuejs-inertia.
// The status select appears only when editing. The form validates on the
// client first, then calls `save`; an ApiError with issues (400) is shown on
// the fields, any other error as an alert above the form.
const props = defineProps<{
  task?: Task
  submitLabel: string
  cancelTo: string
  save: (values: TaskFormValues) => Promise<void>
}>()

const values = reactive<TaskFormValues>({
  title: props.task?.title ?? '',
  description: props.task?.description ?? '',
  ...(props.task ? { status: props.task.status } : {}),
})
const editing = computed(() => props.task !== undefined)
const issues = ref<readonly ValidationIssue[]>([])
const failed = ref(false)
const processing = ref(false)

// Messages for one field, e.g. "Title is required".
function errorFor(field: keyof TaskFormValues): string | undefined {
  const messages = issues.value
    .filter((issue) => issue.path === field)
    .map((issue) => issue.message)
  return messages.length > 0 ? messages.join(', ') : undefined
}

// aria attributes linking an invalid field to its messages.
function fieldAria(field: keyof TaskFormValues) {
  return errorFor(field)
    ? { 'aria-invalid': true, 'aria-describedby': `task_${field}_error` }
    : { 'aria-invalid': undefined, 'aria-describedby': undefined }
}

async function submit() {
  if (processing.value) return
  failed.value = false
  issues.value = validateTaskForm(values)
  if (issues.value.length > 0) return

  processing.value = true
  try {
    await props.save({ ...values })
  } catch (error) {
    if (error instanceof ApiError && error.issues.length > 0) {
      issues.value = error.issues
    } else {
      failed.value = true
    }
  } finally {
    processing.value = false
  }
}
</script>

<template>
  <form class="grid gap-5" novalidate @submit.prevent="submit">
    <ErrorMessage v-if="failed" />

    <div class="grid gap-2 text-xs font-semibold text-foreground/80">
      <label for="task_title">Task name <span class="text-rose-600">*</span></label>
      <input
        id="task_title"
        v-model="values.title"
        type="text"
        name="title"
        required
        :maxlength="TITLE_MAX_LENGTH"
        placeholder="e.g. Prepare project proposal"
        :class="fieldClasses('h-9 py-1')"
        v-bind="fieldAria('title')"
      />
      <p
        v-if="errorFor('title')"
        id="task_title_error"
        class="text-xs font-normal text-destructive"
      >
        {{ errorFor('title') }}
      </p>
    </div>

    <div class="grid gap-2 text-xs font-semibold text-foreground/80">
      <label for="task_description">
        Description <span class="ml-1 text-[11px] font-normal text-muted-foreground">Optional</span>
      </label>
      <textarea
        id="task_description"
        v-model="values.description"
        name="description"
        rows="5"
        placeholder="Add a few details to help you get started..."
        :class="fieldClasses('min-h-28 resize-y py-2')"
        v-bind="fieldAria('description')"
      />
      <p
        v-if="errorFor('description')"
        id="task_description_error"
        class="text-xs font-normal text-destructive"
      >
        {{ errorFor('description') }}
      </p>
    </div>

    <div v-if="editing" class="grid gap-2 text-xs font-semibold text-foreground/80">
      <label for="task_status">Status</label>
      <div class="relative">
        <select
          id="task_status"
          v-model="values.status"
          name="status"
          :class="fieldClasses('h-9 appearance-none pr-8')"
          v-bind="fieldAria('status')"
        >
          <option v-for="option in STATUS_OPTIONS" :key="option.value" :value="option.value">
            {{ option.label }}
          </option>
        </select>
        <ChevronDown
          :size="16"
          class="pointer-events-none absolute top-1/2 right-2.5 -translate-y-1/2 text-muted-foreground"
          aria-hidden="true"
        />
      </div>
      <p
        v-if="errorFor('status')"
        id="task_status_error"
        class="text-xs font-normal text-destructive"
      >
        {{ errorFor('status') }}
      </p>
    </div>

    <div
      class="flex items-center justify-between gap-4 border-t pt-4 text-[10px] text-muted-foreground max-sm:flex-col max-sm:items-start"
    >
      <span><span class="text-rose-600">*</span> Required field</span>
      <div class="flex items-center gap-2 self-end">
        <NuxtLink :to="cancelTo" :class="buttonClasses({ variant: 'outline', size: 'form' })"
          >Cancel</NuxtLink
        >
        <button type="submit" :class="buttonClasses({ size: 'form' })" :disabled="processing">
          <template v-if="processing">Saving…</template>
          <template v-else><Check :size="17" aria-hidden="true" /> {{ submitLabel }}</template>
        </button>
      </div>
    </div>
  </form>
</template>
