import { ref } from 'vue'

export function useToast() {
  const toastMsg = ref('')
  const errorMsg = ref('')

  let timer: number | undefined

  function notify(msg: string) {
    toastMsg.value = msg
    if (timer) window.clearTimeout(timer)
    timer = window.setTimeout(() => {
      if (toastMsg.value === msg) toastMsg.value = ''
    }, 3200)
  }

  function setError(msg: string) {
    errorMsg.value = msg
  }

  function clearError() {
    errorMsg.value = ''
  }

  function copyText(text: string, label = '已复制到剪贴板') {
    navigator.clipboard?.writeText(text)
    notify(label)
  }

  return { toastMsg, errorMsg, notify, setError, clearError, copyText }
}
