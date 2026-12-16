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
