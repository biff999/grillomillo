import http from './http'

export interface Rules {
  content: string
  editor_name: string
  updated_at: string
}

export const rules = {
  async get(): Promise<Rules> {
    const { data } = await http.get<Rules>('/rules')
    return data
  },

  async update(content: string): Promise<Rules> {
    const { data } = await http.put<Rules>('/rules', { content })
    return data
  },
}