import http from './http'

export interface User {
  id: number
  email: string
  name: string
  role: string
  birthday?: string
  avatar: string | null
}

export interface AuthSession {
  token: string
  user: User
}

export interface Profile {
  name: string
  birthday: string | null
}

export const auth = {
  async login(email: string, password: string): Promise<AuthSession> {
    const { data } = await http.post<AuthSession>('/auth/login', { email, password })
    return data
  },

  async setupAccount(token: string, name: string, password: string): Promise<AuthSession> {
    const { data } = await http.post<AuthSession>('/auth/setup', { token, name, password })
    return data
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