// Tailwind class sets for the UI primitives, copied from sandbox-rails-vuejs-inertia
// (app/frontend/lib/ui.ts), which ported them from UiHelper of
// sandbox-rails-hotwire (itself adapted from sandbox-nextjs's shadcn/ui).
// There is no tailwind-merge, so callers add only classes that do not conflict
// with these (pick a variant or size instead of overriding).

const BUTTON_BASE =
  'inline-flex shrink-0 items-center rounded-lg border border-transparent ' +
  'bg-clip-padding font-medium whitespace-nowrap transition-all outline-none select-none ' +
  'focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 active:translate-y-px ' +
  'disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0'

export const BUTTON_VARIANTS = {
  default: 'bg-primary text-primary-foreground hover:bg-primary/80',
  outline: 'border-border bg-background hover:bg-muted hover:text-foreground',
  ghost: 'hover:bg-muted hover:text-foreground',
  destructive:
    'bg-destructive/10 text-destructive hover:bg-destructive/20 ' +
    'focus-visible:border-destructive/40 focus-visible:ring-destructive/20',
  destructiveOutline: 'border-border bg-background text-destructive hover:bg-destructive/10',
} as const

// Sizes also set the horizontal alignment, so `menu` can left-align its content.
export const BUTTON_SIZES = {
  default: 'h-8 justify-center gap-2 px-2.5 text-sm',
  form: 'h-9 justify-center gap-2 px-3 text-xs',
  icon: 'size-8 justify-center',
  menu: 'h-7 w-full justify-start gap-2 px-2.5 text-xs',
} as const

const FIELD_CLASSES =
  'w-full min-w-0 rounded-lg border border-input bg-transparent px-2.5 text-sm font-normal ' +
  'text-foreground transition-colors outline-none placeholder:text-muted-foreground ' +
  'focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 ' +
  'aria-invalid:border-destructive aria-invalid:ring-3 aria-invalid:ring-destructive/20'

const CARD_CLASSES =
  'flex flex-col overflow-hidden bg-card text-sm text-card-foreground shadow-sm ring-1 ring-foreground/5'

export type ButtonVariant = keyof typeof BUTTON_VARIANTS
export type ButtonSize = keyof typeof BUTTON_SIZES

const join = (...classes: (string | undefined)[]) => classes.filter(Boolean).join(' ')

export function buttonClasses({
  variant = 'default',
  size = 'default',
}: { variant?: ButtonVariant; size?: ButtonSize } = {}): string {
  return join(BUTTON_BASE, BUTTON_VARIANTS[variant], BUTTON_SIZES[size])
}

export function fieldClasses(extra?: string): string {
  return join(FIELD_CLASSES, extra)
}

export function cardClasses(extra?: string): string {
  return join(CARD_CLASSES, extra)
}
