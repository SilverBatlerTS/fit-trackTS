import React, { useState } from 'react'
import type maplibregl from 'maplibregl'
import { findRoute } from '../api'

type Props = {
  mapRef: React.MutableRefObject<maplibregl.Map | null>
}

export default function RouteBuilder({ mapRef }: Props) {
  const [startLon, setStartLon] = useState<string>('')
  const [startLat, setStartLat] = useState<string>('')
  const [endLon, setEndLon] = useState<string>('')
  const [endLat, setEndLat] = useState<string>('')
  const [routeType, setRouteType] = useState<string>('road_bike')
    const [loading, setLoading] = useState(false)
    const [error, setError] = useState<string>('')
    const [routeInfo, setRouteInfo] = useState<{ distance: number; costTime: string } | null>(null)

  const findRouteHandler = async () => {
      setError('')
      setLoading(true)
    // Basic validation
    if (!startLon || !startLat || !endLon || !endLat) {
        setError('Please provide all coordinates')
        setLoading(false)
      return
    }

    const payload = {
      start_lon: parseFloat(startLon),
      start_lat: parseFloat(startLat),
      end_lon: parseFloat(endLon),
      end_lat: parseFloat(endLat),
      route_type: routeType,
    }

    try {
      const data = await findRoute(payload)

      // If geometry present, draw on map
      if (data && Array.isArray(data.geometry) && data.geometry.length > 0) {
          const distanceKm = (data.distance_meters / 1000).toFixed(1)
          setRouteInfo({ distance: data.distance_meters, costTime: `${data.cost}m` })
        
        const coords: [number, number][] = data.geometry.map((p: any) => [p.Lon ?? p.lon ?? p.lng ?? p[0], p.Lat ?? p.lat ?? p.latitude ?? p[1]])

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

        if (map.getSource('route')) {
          // @ts-ignore
          ;(map.getSource('route') as any).setData(geojson)
        } else {
          map.addSource('route', { type: 'geojson', data: geojson })
          map.addLayer({
            id: 'route-line',
            type: 'line',
            source: 'route',
            layout: { 'line-join': 'round', 'line-cap': 'round' },
            paint: { 'line-color': '#ff6600', 'line-width': 4 },
          })
        }

        // Fit to bounds
        const lons = coords.map(c => c[0])
        const lats = coords.map(c => c[1])
        const minLon = Math.min(...lons)
        const maxLon = Math.max(...lons)
        const minLat = Math.min(...lats)
        const maxLat = Math.max(...lats)
        map.fitBounds([[minLon, minLat], [maxLon, maxLat]], { padding: 40 })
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
    <div style={{padding: '12px'}}>
      <h3>Route Builder</h3>
      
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

      <div>
        <label>Start Lon</label>
        <input value={startLon} onChange={e => setStartLon(e.target.value)} />
      </div>
      <div>
        <label>Start Lat</label>
        <input value={startLat} onChange={e => setStartLat(e.target.value)} />
      </div>
      <div>
        <label>End Lon</label>
        <input value={endLon} onChange={e => setEndLon(e.target.value)} />
      </div>
      <div>
        <label>End Lat</label>
        <input value={endLat} onChange={e => setEndLat(e.target.value)} />
      </div>
      <div>
        <label>Route Type</label>
        <select value={routeType} onChange={e => setRouteType(e.target.value)}>
          <option value="road_bike">Road Bike</option>
          <option value="mtb">MTB</option>
          <option value="safety">Safety</option>
        </select>
      </div>
      <div style={{marginTop: 8}}>
          <button 
            onClick={findRouteHandler}
            disabled={loading}
            style={{
              width: '100%',
              padding: '8px',
              backgroundColor: loading ? '#ccc' : '#0066cc',
              color: 'white',
              border: 'none',
              borderRadius: '4px',
              cursor: loading ? 'not-allowed' : 'pointer',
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
