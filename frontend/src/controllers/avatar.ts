import { api, avatarUrl } from '@/api'
import { useAuthController } from './auth'
import { defineController } from './defineController'

export const useAvatarController = defineController(() => {
  const auth = useAuthController()

  async function upload(blob: Blob) {
    auth.setUser(await api.avatar.upload(blob))
  }

  async function remove() {
    auth.setUser(await api.avatar.remove())
  }

  return { upload, remove, url: avatarUrl }
})