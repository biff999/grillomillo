import { ref } from 'vue'

export interface SnackbarMessage {
  text: string
  color?: string
  timeout?: number
}

// Shared module-level queue, rendered once by AppSnackbar in App.vue.
const queue = ref<SnackbarMessage[]>([])

function show(message: SnackbarMessage) {
  queue.value.push(message)
}

function success(text: string) {
  show({ text, color: 'success' })
}

function error(text: string) {
  show({ text, color: 'error', timeout: 6000 })
}

export function useSnackbar() {
  return { queue, show, success, error }
}
