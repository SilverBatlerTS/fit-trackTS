import React, { useState, useEffect } from 'react'
import { useAuth } from '../context/AuthContext'
import { getApiBaseUrl } from '../api'

interface Activity {
  id: string
  name: string
  distance_meters: number
  duration_seconds: number
  sport_type: string
  activity_date: string
  processing_status: string
  avg_heart_rate?: number
  max_heart_rate?: number
  avg_watts?: number
  max_watts?: number
  avg_speed_kmh?: number
  elevation_gain_meters?: number
  file_type: string
}

const ALLOWED_EXTENSIONS = ['.fit', '.gpx', '.tcx']
const MAX_FILE_SIZE = 50 * 1024 * 1024 // 50MB

type Props = {
  onSelectActivity?: (activity: Activity) => void
}

export default function ActivityUpload({ onSelectActivity }: Props) {
  const { token } = useAuth()
  const [file, setFile] = useState<File | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [success, setSuccess] = useState(false)
  const [activities, setActivities] = useState<Activity[]>([])
  const [loadingActivities, setLoadingActivities] = useState(false)
  const [filterSport, setFilterSport] = useState<string>('')

  const loadActivities = async () => {
    if (!token) return
    setLoadingActivities(true)
    try {
      const response = await fetch(`${getApiBaseUrl()}/activities?limit=20&offset=0`, {
        headers: { 'Authorization': `Bearer ${token}` }
      })

      if (response.ok) {
        const data = await response.json()
        setActivities(data.activities || [])
      }
    } catch (err) {
      console.error('Failed to load activities:', err)
    } finally {
      setLoadingActivities(false)
    }
  }

  useEffect(() => {
    loadActivities()
  }, [token])

  const validateFile = (file: File): string | null => {
    // Check extension
    const ext = file.name.substring(file.name.lastIndexOf('.')).toLowerCase()
    if (!ALLOWED_EXTENSIONS.includes(ext)) {
      return `Invalid file type. Allowed: ${ALLOWED_EXTENSIONS.join(', ')}`
    }
    
    // Check file size
    if (file.size > MAX_FILE_SIZE) {
      return `File too large. Max size: ${MAX_FILE_SIZE / 1024 / 1024}MB`
    }
    
    return null
  }

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const selected = e.target.files?.[0]
    if (selected) {
      const validationError = validateFile(selected)
      if (validationError) {
        setError(validationError)
        setFile(null)
      } else {
        setFile(selected)
        setError(null)
        setSuccess(false)
      }
    }
  }

  const handleUpload = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!file) {
      setError('Please select a file')
      return
    }

    setLoading(true)
    setError(null)

    try {
      const formData = new FormData()
      formData.append('file', file)

      const response = await fetch(`${getApiBaseUrl()}/activities/upload`, {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${token}`
        },
        body: formData
      })

      if (!response.ok) {
        const data = await response.json()
        const errorMsg = data.error || data.message || `Upload failed: ${response.status} ${response.statusText}`
        throw new Error(errorMsg)
      }

      setSuccess(true)
      setFile(null)
      const fileInput = document.querySelector('input[type="file"]') as HTMLInputElement
      if (fileInput) fileInput.value = ''
      
      // Auto-clear success message after 3 seconds
      setTimeout(() => setSuccess(false), 3000)
      
      // Refresh activities list
      await loadActivities()
    } catch (err: any) {
      setError(err?.message || 'Upload failed')
    } finally {
      setLoading(false)
    }
  }

  const getSportIcon = (sport: string): string => {
    const sportLower = sport?.toLowerCase() || ''
    if (sportLower.includes('run')) return '🏃'
    if (sportLower.includes('bike') || sportLower.includes('cycling')) return '🚴'
    if (sportLower.includes('mtb') || sportLower.includes('mountain')) return '🚵'
    if (sportLower.includes('hike')) return '🥾'
    return '⚽'
  }

  const getStatusBadge = (status: string): { color: string; label: string } => {
    switch (status?.toLowerCase()) {
      case 'completed':
        return { color: '#0a0', label: '✓ Done' }
      case 'processing':
        return { color: '#f90', label: '⏳ Processing' }
      case 'pending':
        return { color: '#0066cc', label: '⏱ Pending' }
      case 'failed':
        return { color: '#c00', label: '✕ Failed' }
      default:
        return { color: '#666', label: status || 'Unknown' }
    }
    } // Closing brace added for getStatusBadge function

  const filteredActivities = filterSport 
    ? activities.filter(a => a.sport_type.toLowerCase().includes(filterSport.toLowerCase()))
    : activities

  const sportTypes = [...new Set(activities.map(a => a.sport_type))]

  const formatDuration = (seconds: number) => {
    const hours = Math.floor(seconds / 3600)
    const minutes = Math.floor((seconds % 3600) / 60)
    if (hours > 0) return `${hours}h ${minutes}m`
    return `${minutes}m`
  }

  return (
    <div style={{ padding: '12px' }}>
      <h3 style={{ margin: '0 0 12px 0', fontSize: '14px', fontWeight: 600 }}>📤 Upload Activity</h3>

      <form onSubmit={handleUpload} style={{ marginBottom: '16px' }}>
        {error && (
          <div style={{
            background: '#fee',
            color: '#c00',
            fontSize: '11px',
            padding: '8px',
            borderRadius: '4px',
            marginBottom: 8,
            border: '1px solid #fcc'
          }}>
            ⚠️ {error}
          </div>
        )}
        {success && (
          <div style={{
            background: '#efe',
            color: '#0a0',
            fontSize: '11px',
            padding: '8px',
            borderRadius: '4px',
            marginBottom: 8,
            border: '1px solid #cfc'
          }}>
            ✓ Uploaded successfully!
          </div>
        )}

        <div style={{ marginBottom: 8 }}>
          <label style={{ display: 'block', fontSize: '11px', marginBottom: 4, fontWeight: 500 }}>
            File (.fit, .gpx, .tcx)
          </label>
          <input
            type="file"
            accept=".fit,.gpx,.tcx"
            onChange={handleFileChange}
            style={{
              width: '100%',
              padding: '6px',
              boxSizing: 'border-box',
              borderRadius: '4px',
              border: file ? '2px solid #0066cc' : '1px solid #ddd',
              fontSize: '11px'
            }}
          />
          {file && (
            <div style={{ fontSize: '10px', color: '#666', marginTop: 4 }}>
              📁 {file.name} ({(file.size / 1024).toFixed(1)} KB)
            </div>
          )}
        </div>

        <button
          type="submit"
          disabled={loading || !file}
          style={{
            width: '100%',
            padding: '8px',
            background: loading || !file ? '#ccc' : '#0066cc',
            color: 'white',
            border: 'none',
            borderRadius: '4px',
            cursor: loading || !file ? 'not-allowed' : 'pointer',
            fontSize: '12px',
            fontWeight: 500
          }}
        >
          {loading ? '⏳ Uploading...' : 'Upload Activity'}
        </button>
      </form>

      <div style={{ borderTop: '1px solid #eee', paddingTop: '12px' }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 8 }}>
          <h4 style={{ margin: 0, fontSize: '13px', fontWeight: 600 }}>📋 Recent Activities ({filteredActivities.length})</h4>
          {loadingActivities && <span style={{ fontSize: '11px', color: '#999' }}>⏳</span>}
        </div>

        {sportTypes.length > 0 && (
          <div style={{ marginBottom: 8, display: 'flex', gap: 6, flexWrap: 'wrap' }}>
            <button
              onClick={() => setFilterSport('')}
              style={{
                padding: '4px 8px',
                fontSize: '10px',
                background: !filterSport ? '#0066cc' : '#f0f0f0',
                color: !filterSport ? 'white' : '#333',
                border: 'none',
                borderRadius: '3px',
                cursor: 'pointer'
              }}
            >
              All
            </button>
            {sportTypes.map(sport => (
              <button
                key={sport}
                onClick={() => setFilterSport(sport)}
                style={{
                  padding: '4px 8px',
                  fontSize: '10px',
                  background: filterSport === sport ? '#0066cc' : '#f0f0f0',
                  color: filterSport === sport ? 'white' : '#333',
                  border: 'none',
                  borderRadius: '3px',
                  cursor: 'pointer'
                }}
              >
                {sport}
              </button>
            ))}
          </div>
        )}

        {loadingActivities ? (
          <p style={{ color: '#666', fontSize: '12px' }}>Loading...</p>
        ) : filteredActivities.length === 0 ? (
          <p style={{ color: '#999', fontSize: '12px' }}>No activities yet</p>
        ) : (
          <div style={{ fontSize: '11px', maxHeight: '220px', overflowY: 'auto' }}>
            {filteredActivities.map(activity => (
              <div
                key={activity.id}
                style={{
                  padding: '10px',
                  borderLeft: '4px solid #0066cc',
                  marginBottom: 8,
                  background: '#fafafa',
                  borderRadius: '4px',
                  cursor: 'pointer',
                  transition: 'all 0.2s'
                }}
                onClick={() => {
                  if (onSelectActivity) onSelectActivity(activity)
                }}
                onMouseEnter={(e) => {
                  (e.currentTarget as HTMLElement).style.background = '#f0f0f0'
                  ;(e.currentTarget as HTMLElement).style.boxShadow = '0 2px 4px rgba(0,0,0,0.1)'
                }}
                onMouseLeave={(e) => {
                  (e.currentTarget as HTMLElement).style.background = '#fafafa'
                  ;(e.currentTarget as HTMLElement).style.boxShadow = 'none'
                }}
              >
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: 4 }}>
                  <div style={{ fontWeight: 600, fontSize: '12px' }}>
                    {getSportIcon(activity.sport_type)} {(activity.distance_meters / 1000).toFixed(2)} km
                  </div>
                  <div style={{
                    fontSize: '10px',
                    background: getStatusBadge(activity.processing_status).color,
                    color: 'white',
                    padding: '2px 6px',
                    borderRadius: '3px',
                    fontWeight: 500
                  }}>
                    {getStatusBadge(activity.processing_status).label}
                  </div>
                </div>

                <div style={{ color: '#666', fontSize: '10px', marginBottom: 4, lineHeight: '1.4' }}>
                  <div>{activity.sport_type} • {formatDuration(activity.duration_seconds)} • {new Date(activity.activity_date).toLocaleDateString()}</div>
                  <div style={{ marginTop: 3, color: '#999' }}>
                    {activity.avg_speed_kmh && `⏱ ${activity.avg_speed_kmh.toFixed(1)} km/h`}
                    {activity.avg_heart_rate && ` • ❤️ ${activity.avg_heart_rate} bpm`}
                    {activity.elevation_gain_meters && ` • ⬆️ ${activity.elevation_gain_meters.toFixed(0)}m`}
                  </div>
                </div>

                <div style={{ fontSize: '9px', color: '#999' }}>
                  {(activity.file_type || '').toUpperCase()} • {activity.name || ''}
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
