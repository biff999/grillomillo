import http from './http'

export interface Vote {
  user_id: number
  user_name: string
  user_avatar: string | null
  score: number
}

export interface Item {
  id: number
  tasting_id: number
  name: string
  price?: number
  votes: Vote[]
  avg_score: number
  rank: number
}

export interface Participant {
  tasting_id: number
  user_id: number
  user_name: string
  user_avatar: string | null
  joined_at: string
}

export interface TastingDetail {
  id: number
  name: string
  created_by: number
  creator_name: string
  created_at: string
  locked: boolean
  items: Item[]
  participants: Participant[]
}

export interface TastingEntry {
  id: number
  name: string
  created_by: number
  creator_name: string
  created_at: string
  locked: boolean
  item_count: number
  participant_count: number
}

export const tastings = {
  async getAll(): Promise<TastingEntry[]> {
    const { data } = await http.get<TastingEntry[]>('/tastings')
    return data ?? []
  },

  async get(id: number): Promise<TastingDetail> {
    const { data } = await http.get<TastingDetail>(`/tastings/${id}`)
    return data
  },

  async create(name: string): Promise<TastingEntry> {
    const { data } = await http.post<TastingEntry>('/tastings', { name })
    return data
  },

  async addItem(id: number, name: string, price: number | null): Promise<void> {
    await http.post(`/tastings/${id}/items`, { name, price })
  },

  async removeItem(tastingId: number, itemId: number): Promise<void> {
    await http.delete(`/tastings/${tastingId}/items/${itemId}`)
  },

  async join(id: number): Promise<void> {
    await http.post(`/tastings/${id}/join`, {})
  },

  async vote(tastingId: number, votes: { item_id: number; score: number }[]): Promise<void> {
    await http.put(`/tastings/${tastingId}/votes`, { votes })
  },
}