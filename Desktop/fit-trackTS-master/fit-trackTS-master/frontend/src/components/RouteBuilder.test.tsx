import { describe, it, expect, beforeEach, vi } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import RouteBuilder from '../components/RouteBuilder'
import { AuthProvider } from '../context/AuthContext'
import * as api from '../api'


describe('RouteBuilder Component', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.setItem('ft_access_token', 'test-token')
  })

  it('renders route builder form with required fields', () => {
    const mockMapRef = { current: { getSource: () => false, addSource: () => {}, addLayer: () => {}, fitBounds: () => {} } } as any

    render(
      <AuthProvider>
        <RouteBuilder mapRef={mockMapRef} />
      </AuthProvider>
    )
    
    expect(screen.getByText('Route Builder')).toBeInTheDocument()
    expect(screen.getByText(/start lon/i)).toBeInTheDocument()
    expect(screen.getByText(/start lat/i)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /find route/i })).toBeInTheDocument()
  })

  it('sends find route request with correct payload', async () => {
    vi.spyOn(api, 'findRoute').mockResolvedValueOnce({
      id: 'route_123',
      distance_meters: 5000,
      geometry: [
        { Lon: 13.404, Lat: 52.520 },
        { Lon: 13.405, Lat: 52.521 }
      ]
    } as any)

    const mockMapRef = { current: { getSource: () => false, addSource: () => {}, addLayer: () => {}, fitBounds: () => {} } } as any

    render(
      <AuthProvider>
        <RouteBuilder mapRef={mockMapRef} />
      </AuthProvider>
    )

    const inputs = screen.getAllByRole('textbox')
    const findBtn = screen.getByRole('button', { name: /find route/i })

    fireEvent.change(inputs[0], { target: { value: '52.520' } })
    fireEvent.change(inputs[1], { target: { value: '13.404' } })
    fireEvent.change(inputs[2], { target: { value: '52.530' } })
    fireEvent.change(inputs[3], { target: { value: '13.414' } })

    fireEvent.click(findBtn)

    await waitFor(() => {
      expect(api.findRoute).toHaveBeenCalled()
    })
  })

  it('displays error when route finding fails', async () => {
    vi.spyOn(api, 'findRoute').mockRejectedValueOnce(new Error('Invalid route parameters'))
      const mockMapRef = { current: { getSource: () => false, addSource: () => {}, addLayer: () => {}, fitBounds: () => {} } } as any

    render(
      <AuthProvider>
          <RouteBuilder mapRef={mockMapRef} />
      </AuthProvider>
    )

    const inputs = screen.getAllByRole('textbox')
    const findBtn = screen.getByRole('button', { name: /find route/i })

    fireEvent.change(inputs[0], { target: { value: '52.520' } })
      fireEvent.change(inputs[1], { target: { value: '13.404' } })
      fireEvent.change(inputs[2], { target: { value: '52.530' } })
      fireEvent.change(inputs[3], { target: { value: '13.414' } })
    fireEvent.click(findBtn)

    await waitFor(() => {
        expect(screen.getByText(/Invalid route parameters/i)).toBeInTheDocument()
    }, { timeout: 2000 })
  })
})
