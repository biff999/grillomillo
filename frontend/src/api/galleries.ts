import http from './http'

export interface Gallery {
  id: number
  name: string
  thumbnail_url: string
  external_url: string
  provider: string
  tags: string
  source_created_at: string
}

export interface GalleryInput {
  name: string
  thumbnail_url: string
  external_url: string
  provider: string
  tags: string[]
  source_created_at: string
}

export interface GalleryMetadata {
  title: string
  thumbnail_url: string
  provider: string
}

export const galleries = {
  async getAll(): Promise<Gallery[]> {
    const { data } = await http.get<Gallery[]>('/galleries')
    return data ?? []
  },

  async create(input: GalleryInput): Promise<void> {
    await http.post('/galleries', input)
  },

  async fetchMetadata(url: string): Promise<GalleryMetadata> {
    const { data } = await http.post<GalleryMetadata>('/galleries/fetch-metadata', { url })
    return data
  },

  async updateTags(id: number, tags: string[]): Promise<void> {
    await http.put(`/galleries/${id}/tags`, { tags })
  },

  async remove(id: number): Promise<void> {
    await http.delete(`/galleries/${id}`)
  },
}