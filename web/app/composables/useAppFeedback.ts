type ToastType = 'success' | 'error' | 'info' | 'warning'

type AppToast = {
  id: number
  type: ToastType
  title: string
  message?: string
}

type ConfirmOptions = {
  title: string
  message: string
  confirmText?: string
  cancelText?: string
  tone?: 'default' | 'danger'
}

type ConfirmState = ConfirmOptions & {
  open: boolean
}

let confirmResolver: ((value: boolean) => void) | null = null

export const useAppFeedback = () => {
  const toasts = useState<AppToast[]>('app-toasts', () => [])
  const confirmState = useState<ConfirmState>('app-confirm', () => ({
    open: false,
    title: '',
    message: '',
    confirmText: '确认',
    cancelText: '取消',
    tone: 'default'
  }))

  const removeToast = (id: number) => {
    toasts.value = toasts.value.filter((toast) => toast.id !== id)
  }

  const pushToast = (toast: Omit<AppToast, 'id'>) => {
    const id = Date.now() + Math.round(Math.random() * 1000)
    toasts.value = [...toasts.value, { id, ...toast }].slice(-4)

    if (process.client) {
      window.setTimeout(() => removeToast(id), 3600)
    }
  }

  const notifySuccess = (title: string, message?: string) => pushToast({ type: 'success', title, message })
  const notifyError = (title: string, message?: string) => pushToast({ type: 'error', title, message })
  const notifyInfo = (title: string, message?: string) => pushToast({ type: 'info', title, message })
  const notifyWarning = (title: string, message?: string) => pushToast({ type: 'warning', title, message })

  const confirmAction = (options: ConfirmOptions) => {
    if (!process.client) return Promise.resolve(false)
    confirmState.value = {
      open: true,
      confirmText: options.confirmText || '确认',
      cancelText: options.cancelText || '取消',
      tone: options.tone || 'default',
      title: options.title,
      message: options.message
    }

    return new Promise<boolean>((resolve) => {
      confirmResolver = resolve
    })
  }

  const resolveConfirm = (value: boolean) => {
    confirmState.value.open = false
    confirmResolver?.(value)
    confirmResolver = null
  }

  return {
    toasts,
    confirmState,
    removeToast,
    notifySuccess,
    notifyError,
    notifyInfo,
    notifyWarning,
    confirmAction,
    resolveConfirm
  }
}
