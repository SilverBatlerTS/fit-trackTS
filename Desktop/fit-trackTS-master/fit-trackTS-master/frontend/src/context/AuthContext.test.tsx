import { describe, it, expect, beforeEach, vi } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { AuthProvider, useAuth } from '../context/AuthContext'
import React from 'react'

// Mock fetch
;(globalThis as { fetch?: unknown }).fetch = vi.fn()

function TestComponent() {
  const { token, isAuthenticated, login, logout } = useAuth()
  return (
    <div>
      <button onClick={() => login('test@test.com', 'password')}>Login</button>
      <button onClick={logout}>Logout</button>
      <div data-testid="status">{isAuthenticated ? 'authenticated' : 'not-authenticated'}</div>
      <div data-testid="token">{token || 'no-token'}</div>
    </div>
  )
}

describe('AuthContext', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
  })

  it('provides initial unauthenticated state', () => {
    render(
      <AuthProvider>
        <TestComponent />
      </AuthProvider>
    )
    expect(screen.getByTestId('status')).toHaveTextContent('not-authenticated')
    expect(screen.getByTestId('token')).toHaveTextContent('no-token')
  })

  it('loads token from localStorage on mount', () => {
    localStorage.setItem('ft_access_token', 'test-token-123')
    render(
      <AuthProvider>
        <TestComponent />
      </AuthProvider>
    )
    expect(screen.getByTestId('token')).toHaveTextContent('test-token-123')
  })

  it('logs out and clears token', async () => {
    localStorage.setItem('ft_access_token', 'test-token')
    render(
      <AuthProvider>
        <TestComponent />
      </AuthProvider>
    )
    
    const logoutBtn = screen.getByText('Logout')
    fireEvent.click(logoutBtn)

    expect(screen.getByTestId('status')).toHaveTextContent('not-authenticated')
    expect(localStorage.getItem('ft_access_token')).toBeNull()
  })

  it('throws error when useAuth called outside provider', () => {
    // Suppress console.error for this test
    const spy = vi.spyOn(console, 'error').mockImplementation(() => {})
    
    expect(() => {
      render(<TestComponent />)
    }).toThrow('useAuth must be used within AuthProvider')
    
    spy.mockRestore()
  })
})
