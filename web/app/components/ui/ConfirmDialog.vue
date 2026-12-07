<script setup lang="ts">
import { ref, watch } from 'vue'

// Shared confirmation dialog for requestConfirm() (utils/confirm.ts), ported
// from sandbox-rails-vuejs-inertia.
const dialog = ref<HTMLDialogElement>()

watch(pendingConfirm, (request) => {
  if (request && !dialog.value?.open) {
    dialog.value!.returnValue = ''
    dialog.value!.showModal()
  }
})

function onClose() {
  const request = pendingConfirm.value
  pendingConfirm.value = null
  request?.resolve(dialog.value?.returnValue === 'confirm')
}
</script>

<template>
  <dialog
    id="confirm-dialog"
    ref="dialog"
    role="alertdialog"
    aria-labelledby="confirm-dialog-title"
    aria-describedby="confirm-dialog-message"
    class="m-auto w-[calc(100%-2rem)] max-w-sm rounded-xl bg-popover p-4 text-popover-foreground shadow-lg ring-1 ring-foreground/10 backdrop:bg-black/10 backdrop:backdrop-blur-xs"
    @close="onClose"
  >
    <form method="dialog" class="grid gap-4">
      <div class="grid gap-1.5 text-left">
        <h2 id="confirm-dialog-title" class="text-base font-medium">
          {{ pendingConfirm?.title ?? 'Delete task?' }}
        </h2>
        <p id="confirm-dialog-message" class="text-sm text-muted-foreground">
          {{ pendingConfirm?.message }}
        </p>
      </div>
      <div
        class="-mx-4 -mb-4 flex flex-col-reverse gap-2 rounded-b-xl border-t bg-muted/50 p-4 sm:flex-row sm:justify-end"
      >
        <button
          type="submit"
          value="cancel"
          :class="buttonClasses({ variant: 'outline' })"
          autofocus
        >
          Cancel
        </button>
        <button type="submit" value="confirm" :class="buttonClasses({ variant: 'destructive' })">
          {{ pendingConfirm?.confirmLabel ?? 'Delete task' }}
        </button>
      </div>
    </form>
  </dialog>
</template>
