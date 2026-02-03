import React, { createContext, useContext, useState, useEffect } from 'react'

export interface AuthContextType {
  token: string | null
  isAuthenticated: boolean
  login: (email: string, password: string) => Promise<void>
  register: (email: string, password: string, username: string) => Promise<void>
  logout: () => void
  loading: boolean
  error: string | null
}

const AuthContext = createContext<AuthContextType | undefined>(undefined)

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [token, setToken] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  // Load token from localStorage on mount
  useEffect(() => {
    try {
      const savedToken = localStorage.getItem('ft_access_token')
      if (savedToken) {
        setToken(savedToken)
      }
    } catch (e) {
      console.error('Error loading auth token:', e)
    }
  }, [])

  const login = async (email: string, password: string) => {
    setLoading(true)
    setError(null)
    try {
      const response = await fetch('http://localhost:8080/api/v1/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password })
      })

      if (!response.ok) {
        const data = await response.json()
        throw new Error(data.error || `Login failed: ${response.status}`)
      }

      const data = await response.json()
      const newToken = data.access_token || data.token
      if (!newToken) {
        throw new Error('No token in response')
      }

      localStorage.setItem('ft_access_token', newToken)
      setToken(newToken)
    } catch (err: any) {
      const message = err?.message || 'Login failed'
      setError(message)
      throw err
    } finally {
      setLoading(false)
    }
  }

  const register = async (email: string, password: string, username: string) => {
    setLoading(true)
    setError(null)
    try {
      const response = await fetch('http://localhost:8080/api/v1/auth/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password, username })
      })

      if (!response.ok) {
        const data = await response.json()
        throw new Error(data.error || `Registration failed: ${response.status}`)
      }

      // After successful registration, login
      await login(email, password)
    } catch (err: any) {
      const message = err?.message || 'Registration failed'
      setError(message)
      throw err
    } finally {
      setLoading(false)
    }
  }

  const logout = () => {
    localStorage.removeItem('ft_access_token')
    setToken(null)
    setError(null)
  }

  const value: AuthContextType = {
    token,
    isAuthenticated: !!token,
    login,
    register,
    logout,
    loading,
    error
  }

  return (
    <AuthContext.Provider value={value}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth(): AuthContextType {
  const context = useContext(AuthContext)
  if (context === undefined) {
    throw new Error('useAuth must be used within AuthProvider')
  }
  return context
}
