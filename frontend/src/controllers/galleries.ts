import { ref } from 'vue'
import { api } from '@/api'
import type { Gallery, GalleryInput } from '@/api'
import { defineController } from './defineController'

export const useGalleriesController = defineController(() => {
  const galleries = ref<Gallery[]>([])

  async function load() {
    galleries.value = await api.galleries.getAll()
  }

  async function create(input: GalleryInput) {
    await api.galleries.create(input)
    await load()
  }

  async function updateTags(id: number, tags: string[]) {
    await api.galleries.updateTags(id, tags)
    await load()
  }

  async function remove(id: number) {
    await api.galleries.remove(id)
    galleries.value = galleries.value.filter((g) => g.id !== id)
  }

  return { galleries, load, create, updateTags, remove, fetchMetadata: api.galleries.fetchMetadata }
})