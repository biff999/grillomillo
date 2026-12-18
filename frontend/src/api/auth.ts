import http from './http'

export interface User {
  id: number
  email: string
  name: string
  role: string
  birthday?: string
  avatar: string | null
}

export interface Profile {
  name: string
  birthday: string | null
}

// The session lives in an HttpOnly cookie that the backend sets and the browser
// sends along; the frontend never sees the token.
export const auth = {
  async login(email: string, password: string): Promise<User> {
    const { data } = await http.post<User>('/auth/login', { email, password })
    return data
  },

  async setupAccount(token: string, name: string, password: string): Promise<User> {
    const { data } = await http.post<User>('/auth/setup', { token, name, password })
    return data
  },

  async logout(): Promise<void> {
    await http.post('/auth/logout')
  },

  async forgotPassword(email: string): Promise<void> {
    await http.post('/auth/forgot-password', { email })
  },

  async resetPassword(token: string, password: string): Promise<void> {
    await http.post('/auth/reset-password', { token, password })
  },

  async me(): Promise<User> {
    const { data } = await http.get<User>('/auth/me')
    return data
  },

  async updateMe(profile: Profile): Promise<User> {
    const { data } = await http.put<User>('/auth/me', profile)
    return data
  },
}