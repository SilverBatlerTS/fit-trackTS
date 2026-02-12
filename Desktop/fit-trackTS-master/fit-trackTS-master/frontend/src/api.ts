import axios, { type AxiosRequestHeaders } from 'axios'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE || 'http://localhost:8080/api/v1',
  timeout: 15000
})

// attach token from localStorage on each request if present
api.interceptors.request.use((config) => {
  try {
    const token = localStorage.getItem('ft_access_token')
    if (token) {
      const headers = (config.headers ?? {}) as Record<string, string>
      headers['Authorization'] = `Bearer ${token}`
      config.headers = headers as AxiosRequestHeaders
    }
  } catch (e) {
    // ignore (e.g., SSR/no-localstorage)
  }
  return config
})

api.interceptors.response.use(
  (resp) => resp,
  (err) => {
    const status = err?.response?.status
    if (status === 401) {
      try {
        localStorage.removeItem('ft_access_token')
      } catch (e) {
        // ignore
      }

      try {
        window.dispatchEvent(new Event('ft:unauthorized'))
      } catch (e) {
        // ignore
      }
    }
    return Promise.reject(err)
  }
)

export interface FindRoutePayload {
  start_lon: number
  start_lat: number
  end_lon: number
  end_lat: number
  route_type: 'road_bike' | 'mtb' | 'safety'
}

export async function findRoute(payload: FindRoutePayload) {
  const resp = await api.post('/routes', payload)
  return resp.data
}

export async function getActivityGeometry(activityId: string) {
  const resp = await api.get(`/activities/${activityId}/geometry`)
  return resp.data
}

export default api

/** Base URL for API (no trailing slash). Used for MVT tile URLs that MapLibre fetches directly. */
export function getApiBaseUrl(): string {
  return import.meta.env.VITE_API_BASE || 'http://localhost:8080/api/v1'
}

/** URL template for heatmap MVT tiles. MapLibre substitutes {z},{x},{y}. */
export function getHeatmapMvtTileUrl(): string {
  return `${getApiBaseUrl()}/heatmap/mvt/{z}/{x}/{y}`
}
