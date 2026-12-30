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
    }, 3000)
  }

  function setError(msg: string) {
    errorMsg.value = msg
  }

  function clearError() {
    errorMsg.value = ''
  }

  return { toastMsg, errorMsg, notify, setError, clearError }
}
