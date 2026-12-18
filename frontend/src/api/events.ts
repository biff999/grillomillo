import http from './http'

export type EventStatus = 'accepted' | 'declined' | 'maybe'

export interface EventResponse {
  event_id: number
  user_id: number
  user_name: string
  user_avatar: string | null
  status: EventStatus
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

export interface EventInput {
  title: string
  date: string
  description: string | null
  location: string | null
}

export const events = {
  async getAll(): Promise<EventDetail[]> {
    const { data } = await http.get<EventDetail[]>('/events')
    return data ?? []
  },

  async create(input: EventInput): Promise<void> {
    await http.post('/events', input)
  },

  async update(id: number, input: EventInput): Promise<void> {
    await http.put(`/events/${id}`, input)
  },

  async remove(id: number): Promise<void> {
    await http.delete(`/events/${id}`)
  },

  async respond(id: number, status: EventStatus): Promise<EventDetail> {
    const { data } = await http.put<EventDetail>(`/events/${id}/respond`, { status })
    return data
  },

  async getIcal(id: number): Promise<Blob> {
    const { data } = await http.get<Blob>(`/events/${id}/ical`, { responseType: 'blob' })
    return data
  },
}