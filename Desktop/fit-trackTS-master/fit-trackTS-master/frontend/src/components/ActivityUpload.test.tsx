import React from 'react'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { describe, it, expect, beforeEach, vi } from 'vitest'
import ActivityUpload from './ActivityUpload'
import { AuthProvider } from '../context/AuthContext'

describe('ActivityUpload Component', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
    localStorage.setItem('ft_access_token', 'test-token')
    // Default mock so loadActivities() does not read .ok of undefined
    ;(globalThis as { fetch?: unknown }).fetch = vi.fn().mockResolvedValue({ ok: false, json: async () => ({}) })
  })

  it('renders file upload form', () => {
    const { container } = render(
      <AuthProvider>
        <ActivityUpload />
      </AuthProvider>
    )

    expect(screen.getByRole('heading', { name: /upload activity/i })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /upload activity/i })).toBeInTheDocument()
    // ensure there is a file input
    expect(container.querySelector('input[type="file"]')).toBeInTheDocument()
  })

  it('handles file selection with valid file', () => {
    const { container } = render(
      <AuthProvider>
        <ActivityUpload />
      </AuthProvider>
    )

    const input = container.querySelector('input[type="file"]') as HTMLInputElement
    const file = new File(['test'], 'activity.fit', { type: 'application/octet-stream' })

    fireEvent.change(input, { target: { files: [file] } })

    const uploadBtn = screen.getByRole('button', { name: /upload activity/i })
    expect(uploadBtn).not.toBeDisabled()
    expect(screen.getByText(/activity\.fit/)).toBeInTheDocument()
  })

  it('validates file extension', () => {
    const { container } = render(
      <AuthProvider>
        <ActivityUpload />
      </AuthProvider>
    )

    const input = container.querySelector('input[type="file"]') as HTMLInputElement
    const file = new File(['test'], 'activity.txt', { type: 'text/plain' })

    fireEvent.change(input, { target: { files: [file] } })

    expect(screen.getByText(/invalid file type/i)).toBeInTheDocument()
  })

  it('displays recent activities with formatting', async () => {
    ;(globalThis as { fetch?: unknown }).fetch = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        activities: [
          {
            id: '1',
            name: 'Test Activity',
            distance_meters: 5000,
            duration_seconds: 1800,
            sport_type: 'road_bike',
            activity_date: '2024-01-01T12:00:00Z',
            file_type: 'gpx',
            processing_status: 'completed'
          }
        ],
        total: 1,
        limit: 20,
        offset: 0
      })
    })

    render(
      <AuthProvider>
        <ActivityUpload />
      </AuthProvider>
    )

    await waitFor(() => {
      expect(screen.getByText(/5\.00 km/i)).toBeInTheDocument()
      expect(screen.getAllByText(/road_bike/i).length).toBeGreaterThan(0)
      expect(screen.getByText(/30m/i)).toBeInTheDocument()
    })
  })
})
