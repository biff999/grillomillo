import { ref } from 'vue'
import { api } from '@/api'
import type { TastingEntry } from '@/api'
import { defineController } from './defineController'

export const useTastingsController = defineController(() => {
  const tastings = ref<TastingEntry[]>([])

  async function load() {
    tastings.value = await api.tastings.getAll()
  }

  /** Creates a tasting and returns its id. */
  async function create(name: string): Promise<number> {
    const tasting = await api.tastings.create(name)
    return tasting.id
  }

  return { tastings, load, create }
})