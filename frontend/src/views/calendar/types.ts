export interface EventResponse {
  event_id: number
  user_id: number
  user_name: string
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
  responses: EventResponse[]
}
