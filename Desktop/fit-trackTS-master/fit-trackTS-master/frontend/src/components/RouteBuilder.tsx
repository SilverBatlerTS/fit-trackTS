import React, { useState } from 'react'
import maplibregl, { type Map } from 'maplibre-gl'
import { findRoute, type FindRoutePayload } from '../api'

type Props = {
  mapRef: React.MutableRefObject<Map | null>
  startPoint: { lon: number; lat: number } | null
  endPoint: { lon: number; lat: number } | null
  selectMode: 'start' | 'end' | null
  onSelectModeChange: (mode: 'start' | 'end' | null) => void
  onReset: () => void
}

export default function RouteBuilder({ mapRef, startPoint, endPoint, selectMode, onSelectModeChange, onReset }: Props) {
  const [routeType, setRouteType] = useState<FindRoutePayload['route_type']>('road_bike')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string>('')
  const [routeInfo, setRouteInfo] = useState<{ distance: number; costTime: string } | null>(null)

  const canBuild = !!startPoint && !!endPoint

  const findRouteHandler = async () => {
    setError('')
    setLoading(true)

    if (!startPoint || !endPoint) {
      setError('Pick start and end points on the map')
      setLoading(false)
      return
    }

    const payload: FindRoutePayload = {
      start_lon: startPoint.lon,
      start_lat: startPoint.lat,
      end_lon: endPoint.lon,
      end_lat: endPoint.lat,
      route_type: routeType,
    }

    try {
      const data = await findRoute(payload)

      // If geometry present, draw on map
      if (data && Array.isArray(data.geometry) && data.geometry.length > 0) {
          setRouteInfo({ distance: data.distance_meters, costTime: `${data.cost}m` })

        const coords: [number, number][] = []
        for (const p of data.geometry as unknown[]) {
          if (Array.isArray(p) && p.length >= 2 && typeof p[0] === 'number' && typeof p[1] === 'number') {
            coords.push([p[0], p[1]])
            continue
          }

          if (typeof p === 'object' && p !== null) {
            const obj = p as Record<string, unknown>
            const lon = (obj.Lon ?? obj.lon ?? obj.lng) as unknown
            const lat = (obj.Lat ?? obj.lat ?? obj.latitude) as unknown
            if (typeof lon === 'number' && typeof lat === 'number') {
              coords.push([lon, lat])
              continue
            }
          }
        }

        if (coords.length < 2) {
          setError('Route found but geometry is invalid')
          return
        }

        const geojson = {
          type: 'FeatureCollection',
          features: [
            {
              type: 'Feature',
              geometry: {
                type: 'LineString',
                coordinates: coords,
              },
              properties: {},
            },
          ],
        }

        const map = mapRef.current
        if (!map) return

        if (!map.getSource('route')) {
          setError('Route layer is not ready yet. Please try again.')
          return
        }

        // @ts-ignore
        ;(map.getSource('route') as any).setData(geojson)

        // Fit to bounds
        const bounds = new maplibregl.LngLatBounds(coords[0], coords[0])
        for (const c of coords) bounds.extend(c)
        map.fitBounds(bounds, { padding: 60, duration: 600 })
      } else {
        setError('Route found but no geometry returned')
      }
    } catch (err: any) {
      setError('Failed to find route: ' + (err?.message || err))
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="ft-card">
      <div className="ft-card-title">Route Builder</div>
      
        {error && (
          <div style={{
            padding: '8px',
            marginBottom: '12px',
            backgroundColor: '#ffebee',
            color: '#c62828',
            borderRadius: '4px',
            fontSize: '12px',
            border: '1px solid #ef5350'
          }}>
            ❌ {error}
          </div>
        )}

        {routeInfo && (
          <div style={{
            padding: '8px',
            marginBottom: '12px',
            backgroundColor: '#e8f5e9',
            color: '#2e7d32',
            borderRadius: '4px',
            fontSize: '12px',
            border: '1px solid #81c784'
          }}>
            ✅ Route found: {(routeInfo.distance / 1000).toFixed(1)} km • {routeInfo.costTime}
          </div>
        )}

      <div className="ft-row ft-row--between" style={{ gap: 8 }}>
        <button
          type="button"
          className={`ft-btn ${selectMode === 'start' ? 'ft-btn--active' : ''}`}
          onClick={() => onSelectModeChange(selectMode === 'start' ? null : 'start')}
        >
          Pick Start
        </button>
        <button
          type="button"
          className={`ft-btn ${selectMode === 'end' ? 'ft-btn--active' : ''}`}
          onClick={() => onSelectModeChange(selectMode === 'end' ? null : 'end')}
        >
          Pick End
        </button>
        <button type="button" className="ft-btn" onClick={onReset}>
          Reset
        </button>
      </div>

      <div className="ft-field">
        <div className="ft-label">Start</div>
        <div className="ft-value">
          {startPoint ? `${startPoint.lat.toFixed(5)}, ${startPoint.lon.toFixed(5)}` : 'Not set'}
        </div>
      </div>
      <div className="ft-field">
        <div className="ft-label">End</div>
        <div className="ft-value">
          {endPoint ? `${endPoint.lat.toFixed(5)}, ${endPoint.lon.toFixed(5)}` : 'Not set'}
        </div>
      </div>

      <div>
        <label>Route Type</label>
        <select value={routeType} onChange={e => setRouteType(e.target.value as FindRoutePayload['route_type'])}>
          <option value="road_bike">Road Bike</option>
          <option value="mtb">MTB</option>
          <option value="safety">Safety</option>
        </select>
      </div>
      <div style={{marginTop: 8}}>
          <button 
            onClick={findRouteHandler}
            disabled={loading || !canBuild}
            style={{
              width: '100%',
              padding: '8px',
              backgroundColor: loading || !canBuild ? '#ccc' : '#0066cc',
              color: 'white',
              border: 'none',
              borderRadius: '4px',
              cursor: loading || !canBuild ? 'not-allowed' : 'pointer',
              fontSize: '12px',
              fontWeight: '500'
            }}
          >
            {loading ? '🔄 Finding...' : '🗺️ Find Route'}
          </button>
      </div>
    </div>
  )
}
