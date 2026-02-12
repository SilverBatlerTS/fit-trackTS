import { describe, it, expect, beforeEach, vi } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import Login from './Login'
import { AuthProvider } from '../../context/AuthContext'

;(globalThis as { fetch?: unknown }).fetch = vi.fn()

describe('Login Component', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
  })

  it('renders login form with email and password fields', () => {
    render(
      <AuthProvider>
        <Login />
      </AuthProvider>
    )
    expect(screen.getByText('Login')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /sign in/i })).toBeInTheDocument()
    const inputs = screen.getAllByRole('textbox')
    expect(inputs.length).toBeGreaterThanOrEqual(1)
  })

  it('updates form inputs on change', () => {
    render(
      <AuthProvider>
        <Login />
      </AuthProvider>
    )
    const inputs = screen.getAllByRole('textbox')
    const emailInput = inputs[0] as HTMLInputElement

    fireEvent.change(emailInput, { target: { value: 'test@example.com' } })
    expect(emailInput.value).toBe('test@example.com')
  })

  it('shows error on login failure', async () => {
    ;((globalThis as unknown as { fetch?: ReturnType<typeof vi.fn> }).fetch!).mockResolvedValueOnce({
      ok: false,
      status: 401,
      json: async () => ({ error: 'Invalid credentials' })
    })

    render(
      <AuthProvider>
        <Login />
      </AuthProvider>
    )

    const inputs = screen.getAllByRole('textbox')
    const submitBtn = screen.getByRole('button', { name: /sign in/i })

    fireEvent.change(inputs[0], { target: { value: 'test@test.com' } })
    fireEvent.click(submitBtn)

    await waitFor(() => {
      expect(screen.getByText(/invalid credentials/i)).toBeInTheDocument()
    })
  })

  it('disables submit button while loading', async () => {
    ;((globalThis as unknown as { fetch?: ReturnType<typeof vi.fn> }).fetch!).mockImplementationOnce(
      () => new Promise(resolve => setTimeout(() => resolve({ ok: true, json: async () => ({ access_token: 'token' }) }), 100))
    )

    render(
      <AuthProvider>
        <Login />
      </AuthProvider>
    )

    const inputs = screen.getAllByRole('textbox')
    const submitBtn = screen.getByRole('button', { name: /sign in/i }) as HTMLButtonElement

    fireEvent.change(inputs[0], { target: { value: 'test@test.com' } })
    fireEvent.click(submitBtn)

    expect(submitBtn.disabled).toBe(true)
    expect(submitBtn).toHaveTextContent(/signing in/i)
  })
})
