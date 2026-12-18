import http from './http'

export interface Invite {
  id: number
  email: string
  role: string
  expires_at: string
  created_at: string
}

export const invites = {
  async getAll(): Promise<Invite[]> {
    const { data } = await http.get<Invite[]>('/invites')
    return data ?? []
  },

  /** Sends the invitation email and returns the server's confirmation message. */
  async create(email: string, role: string): Promise<string> {
    const { data } = await http.post<{ message: string }>('/auth/invite', { email, role })
    return data.message
  },

  async remove(id: number): Promise<void> {
    await http.delete(`/invites/${id}`)
  },
}