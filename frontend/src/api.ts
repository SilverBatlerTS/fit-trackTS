import axios from 'axios'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE || 'http://localhost:8080/api/v1',
  timeout: 15000
})

// attach token from localStorage on each request if present
api.interceptors.request.use((config) => {
  try {
    const token = localStorage.getItem('ft_access_token')
    if (token) {
      config.headers = config.headers || {}
      config.headers['Authorization'] = `Bearer ${token}`
    }
  } catch (e) {
    // ignore (e.g., SSR/no-localstorage)
  }
  return config
})

export async function findRoute(payload: any) {
  const resp = await api.post('/routes', payload)
  return resp.data
}

export default api
