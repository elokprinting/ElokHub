import { ref } from 'vue'

export type ConfirmDialogVariant = 'danger' | 'warning' | 'default'

export interface ConfirmDialogOptions {
  title: string
  message: string
  confirmLabel?: string
  cancelLabel?: string
  danger?: boolean
  variant?: ConfirmDialogVariant
}

interface ActiveConfirmState extends ConfirmDialogOptions {
  variant: ConfirmDialogVariant
  resolve: (value: boolean) => void
}

const activeDialog = ref<ActiveConfirmState | null>(null)

export function confirmAction(opts: ConfirmDialogOptions): Promise<boolean> {
  return new Promise((resolve) => {
    if (activeDialog.value) {
      activeDialog.value.resolve(false)
    }
    const resolvedVariant: ConfirmDialogVariant =
      opts.variant ?? (opts.danger === false ? 'default' : 'danger')
    activeDialog.value = {
      title: opts.title,
      message: opts.message,
      confirmLabel: opts.confirmLabel || 'Ya, Lanjutkan',
      cancelLabel: opts.cancelLabel || 'Batal',
      danger: resolvedVariant === 'danger',
      variant: resolvedVariant,
      resolve,
    }
  })
}

export function resolveConfirmDialog(accepted: boolean) {
  const cur = activeDialog.value
  activeDialog.value = null
  if (cur) cur.resolve(accepted)
}

export function useConfirmDialogState() {
  return {
    activeDialog,
    resolveConfirmDialog,
  }
}
