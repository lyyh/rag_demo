import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

import type { LoginResponse, User } from '@shared/types'

const tokenKey = 'rag-demo-token'
const userKey = 'rag-demo-user'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string | null>(localStorage.getItem(tokenKey))
  const user = ref<User | null>(readUser())

  const isAdmin = computed(() => user.value?.role === 'admin')

  function setSession(session: LoginResponse) {
    token.value = session.token
    user.value = session.user
    localStorage.setItem(tokenKey, session.token)
    localStorage.setItem(userKey, JSON.stringify(session.user))
  }

  function logout() {
    token.value = null
    user.value = null
    localStorage.removeItem(tokenKey)
    localStorage.removeItem(userKey)
  }

  return { token, user, isAdmin, setSession, logout }
})

function readUser(): User | null {
  const raw = localStorage.getItem(userKey)
  if (!raw) return null
  try {
    return JSON.parse(raw) as User
  } catch {
    localStorage.removeItem(userKey)
    return null
  }
}
