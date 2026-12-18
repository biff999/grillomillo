import http from './http'

export interface Member {
  id: number
  email: string
  name: string
  role: string
  avatar: string | null
  created_at: string
}

export const members = {
  async getAll(): Promise<Member[]> {
    const { data } = await http.get<Member[]>('/members')
    return data ?? []
  },

  async updateRole(id: number, role: string): Promise<void> {
    await http.put(`/members/${id}/role`, { role })
  },

  async remove(id: number): Promise<void> {
    await http.delete(`/members/${id}`)
  },
}