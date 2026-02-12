import React, { useEffect, useState } from 'react'
import api from '../api'

interface HotEdge {
  id: number
  name: string
  highway: string
  popularity_score: number
  length_meters: number
  surface?: string
  maxspeed?: number
}

interface HeatmapStatsProps {
  visible: boolean
}

export default function HeatmapStats({ visible }: HeatmapStatsProps) {
  const [edges, setEdges] = useState<HotEdge[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!visible) return

    fetchHotEdges()
    const interval = setInterval(fetchHotEdges, 5000) // Refresh every 5 seconds

    return () => clearInterval(interval)
  }, [visible])

  const fetchHotEdges = async () => {
    try {
      setLoading(true)
      setError(null)
      const response = await api.get('/heatmap/hot-edges?limit=10')
      setEdges(response.data.data || [])
    } catch (err: any) {
      setError(err.message || 'Failed to fetch heatmap stats')
      console.error('Error fetching hot edges:', err)
    } finally {
      setLoading(false)
    }
  }

  if (!visible) return null

  return (
    <div style={{
      width: '280px',
      background: 'white',
      borderRight: '1px solid #e5e7eb',
      display: 'flex',
      flexDirection: 'column',
      maxHeight: '600px'
    }}>
      <div style={{
        padding: '12px',
        borderBottom: '1px solid #e5e7eb',
        background: '#f9fafb',
        fontWeight: 600,
        fontSize: '13px'
      }}>
        🔥 Top Streets (Popularity)
      </div>

      {error && (
        <div style={{
          padding: '8px 12px',
          background: '#fee2e2',
          color: '#991b1b',
          fontSize: '11px',
          borderBottom: '1px solid #e5e7eb'
        }}>
          {error}
        </div>
      )}

      <div style={{
        flex: 1,
        overflowY: 'auto',
        fontSize: '12px'
      }}>
        {loading && (
          <div style={{ padding: '12px', color: '#666', textAlign: 'center' }}>
            Loading...
          </div>
        )}

        {!loading && edges.length === 0 && (
          <div style={{ padding: '12px', color: '#999', textAlign: 'center' }}>
            No activity data yet
          </div>
        )}

        {edges.map((edge, idx) => (
          <div
            key={edge.id}
            style={{
              padding: '8px 12px',
              borderBottom: '1px solid #f0f0f0'
            }}
            onMouseEnter={(e) => e.currentTarget.style.backgroundColor = '#f9fafb'}
            onMouseLeave={(e) => e.currentTarget.style.backgroundColor = 'transparent'}
          >
            <div style={{
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'baseline',
              marginBottom: 4
            }}>
              <div style={{ fontWeight: 500, color: '#111' }}>
                {idx + 1}. {edge.name || `Road ${edge.id}`}
              </div>
              <div style={{
                background: getHotColor(edge.popularity_score),
                color: 'white',
                padding: '2px 6px',
                borderRadius: '3px',
                fontSize: '11px',
                fontWeight: 600
              }}>
                {edge.popularity_score}
              </div>
            </div>
            <div style={{
              fontSize: '11px',
              color: '#666',
              display: 'flex',
              justifyContent: 'space-between'
            }}>
              <span>{edge.highway || 'unknown'}</span>
              <span>{(edge.length_meters / 1000).toFixed(1)} km</span>
            </div>
            {edge.surface && (
              <div style={{ fontSize: '10px', color: '#999', marginTop: 2 }}>
                🛣️ {edge.surface}
              </div>
            )}
          </div>
        ))}
      </div>
    </div>
  )
}

function getHotColor(popularity: number): string {
  if (popularity >= 75) return '#ef4444' // red-500
  if (popularity >= 50) return '#f97316' // orange-500
  if (popularity >= 25) return '#eab308' // yellow-500
  if (popularity >= 10) return '#06b6d4' // cyan-500
  return '#3b82f6' // blue-500
}
