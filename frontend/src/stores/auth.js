import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import api from '@/utils/api'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || '')
  const user = ref(JSON.parse(localStorage.getItem('user') || 'null'))

  const isAuthenticated = computed(() => !!token.value)

  function setToken(newToken) {
    token.value = newToken
    localStorage.setItem('token', newToken)
  }

  function setUser(userData) {
    user.value = userData
    localStorage.setItem('user', JSON.stringify(userData))
  }

  async function login(username, password) {
    try {
      const response = await api.post('/login', { username, password })
      setToken(response.data.token)
      setUser({
        id: response.data.user_id,
        username: response.data.username
      })
      return { success: true }
    } catch (error) {
      return {
        success: false,
        message: error.response?.data?.error || '登录失败'
      }
    }
  }

  async function register(username, password, email) {
    try {
      await api.post('/register', { username, password, email })
      return { success: true }
    } catch (error) {
      return {
        success: false,
        message: error.response?.data?.error || '注册失败'
      }
    }
  }

  function logout() {
    token.value = ''
    user.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('user')
  }

  return {
    token,
    user,
    isAuthenticated,
    login,
    register,
    logout
  }
})

