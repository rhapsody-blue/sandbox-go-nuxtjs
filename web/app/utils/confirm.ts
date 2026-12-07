import { shallowRef } from 'vue'

// Ported from sandbox-rails-vuejs-inertia (lib/confirm.ts). Named
// requestConfirm, not confirm, so the auto-import does not shadow
// window.confirm.

export type ConfirmOptions = {
  message: string
  title?: string
  confirmLabel?: string
}

type PendingConfirm = ConfirmOptions & { resolve: (confirmed: boolean) => void }

// The request ConfirmDialog (mounted once in the default layout) is showing, if any.
export const pendingConfirm = shallowRef<PendingConfirm | null>(null)

// Styled replacement for window.confirm. Resolves to true when the user
// clicks the confirm button, false when they cancel or press Escape.
export function requestConfirm(options: ConfirmOptions): Promise<boolean> {
  pendingConfirm.value?.resolve(false)
  return new Promise((resolve) => {
    pendingConfirm.value = { ...options, resolve }
  })
}
