export interface EventResponse {
  event_id: number
  user_id: number
  user_name: string
  user_avatar: string | null
  status: 'accepted' | 'declined' | 'maybe'
}

export interface EventDetail {
  id: number
  title: string
  date: string
  description?: string
  location?: string
  created_by: number
  creator_name: string
  created_at: string
  birthday_user_id?: number
  responses: EventResponse[]
}
