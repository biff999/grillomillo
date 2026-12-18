import { ref } from 'vue'
import { api } from '@/api'
import { defineController } from './defineController'

export const useRulesController = defineController(() => {
  const content = ref('')
  const editorName = ref('')
  const updatedAt = ref('')

  function apply(rules: { content: string; editor_name: string; updated_at: string }) {
    content.value = rules.content ?? ''
    editorName.value = rules.editor_name ?? ''
    updatedAt.value = rules.updated_at ?? ''
  }

  async function load() {
    apply(await api.rules.get())
  }

  async function save(html: string) {
    apply(await api.rules.update(html))
  }

  return { content, editorName, updatedAt, load, save }
})