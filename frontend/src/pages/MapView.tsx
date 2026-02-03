import React, { useEffect, useRef, useState } from 'react'
import maplibregl from 'maplibre-gl'
import 'maplibre-gl/dist/maplibre-gl.css'
import RouteBuilder from '../components/RouteBuilder'
import ActivityUpload from '../components/ActivityUpload'

export default function MapView() {
  const mapContainer = useRef<HTMLDivElement | null>(null)
  const mapRef = useRef<maplibregl.Map | null>(null)
  const [showHeatmap, setShowHeatmap] = useState(false)
  const [zoom, setZoom] = useState(12)

  useEffect(() => {
    if (mapRef.current) return
    mapRef.current = new maplibregl.Map({
      container: mapContainer.current as HTMLDivElement,
      style: 'https://demotiles.maplibre.org/style.json',
      center: [13.405, 52.52],
      zoom: zoom
    })

    mapRef.current.on('load', () => {
      if (!mapRef.current) return

      // Add MVT heatmap source (will be populated by backend)
      if (!mapRef.current.getSource('heatmap-mvt')) {
        mapRef.current.addSource('heatmap-mvt', {
          type: 'vector',
          tiles: ['http://localhost:8080/api/v1/heatmap/mvt/{z}/{x}/{y}'],
          minzoom: 10,
          maxzoom: 18
        })

        // Add heatmap line layer for MVT tiles
        mapRef.current.addLayer({
          id: 'heatmap-lines',
          type: 'line',
          source: 'heatmap-mvt',
          'source-layer': 'heatmap',
          layout: {
            'line-join': 'round',
            'line-cap': 'round'
          },
          paint: {
            // Color interpolation based on popularity_score (0-100)
            'line-color': [
              'interpolate',
              ['linear'],
              ['get', 'popularity_score'],
              0, '#0000ff',      // Cold (blue) for 0 popularity
              25, '#00ffff',     // Cool (cyan)
              50, '#ffff00',     // Warm (yellow)
              75, '#ff7f00',     // Hot (orange)
              100, '#ff0000'     // Very hot (red) for 100 popularity
            ],
            'line-width': [
              'interpolate',
              ['linear'],
              ['zoom'],
              10, 1,
              18, 5
            ],
            'line-opacity': 0.8
          }
        })
      }

      // Add geojson source for route visualization
      if (!mapRef.current.getSource('route')) {
        mapRef.current.addSource('route', {
          type: 'geojson',
          data: {
            type: 'FeatureCollection',
            features: []
          }
        })

        mapRef.current.addLayer({
          id: 'route-line',
          type: 'line',
          source: 'route',
          layout: {
            'line-join': 'round',
            'line-cap': 'round'
          },
          paint: {
            'line-color': '#0066cc',
            'line-width': 3,
            'line-opacity': 0.9
          }
        })
      }
    })

    const handleZoom = () => {
      setZoom(mapRef.current?.getZoom() ?? 12)
    }

    mapRef.current.on('zoom', handleZoom)

    return () => {
      mapRef.current?.off('zoom', handleZoom)
      mapRef.current?.remove()
      mapRef.current = null
    }
  }, [])

  return (
    <div style={{display: 'flex', height: '100%'}}>
      <div style={{width: '340px', borderRight: '1px solid #e5e7eb', display: 'flex', flexDirection: 'column'}}>
        <div style={{flex: 1, overflowY: 'auto'}}>
          <div style={{ padding: '8px', borderBottom: '1px solid #eee', background: '#f9fafb' }}>
            <label style={{ fontSize: '12px', cursor: 'pointer', display: 'flex', alignItems: 'center' }}>
              <input
                type="checkbox"
                checked={showHeatmap}
                onChange={(e) => {
                  setShowHeatmap(e.target.checked)
                  if (mapRef.current) {
                    mapRef.current.setLayoutProperty('heatmap-lines', 'visibility', e.target.checked ? 'visible' : 'none')
                  }
                }}
                style={{ marginRight: 6 }}
              />
              <span>Show Heatmap (Zoom: {zoom.toFixed(0)})</span>
            </label>
          </div>

          <ActivityUpload />
        </div>

        <div style={{ borderTop: '1px solid #eee' }}>
          <RouteBuilder mapRef={mapRef} />
        </div>
      </div>

      <div ref={mapContainer} style={{flex: 1}} />

      {showHeatmap && (
        <div style={{
          position: 'absolute',
          bottom: '20px',
          right: '20px',
          background: 'white',
          padding: '12px',
          borderRadius: '4px',
          boxShadow: '0 2px 8px rgba(0,0,0,0.15)',
          fontSize: '12px',
          minWidth: '180px'
        }}>
          <div style={{ fontWeight: 'bold', marginBottom: 8 }}>Popularity Heatmap</div>
          <div style={{ display: 'flex', alignItems: 'center', marginBottom: 4 }}>
            <div style={{ width: 16, height: 16, background: '#0000ff', marginRight: 8, borderRadius: '2px' }} />
            <span>0 (Cold)</span>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', marginBottom: 4 }}>
            <div style={{ width: 16, height: 16, background: '#00ffff', marginRight: 8, borderRadius: '2px' }} />
            <span>25 (Cool)</span>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', marginBottom: 4 }}>
            <div style={{ width: 16, height: 16, background: '#ffff00', marginRight: 8, borderRadius: '2px' }} />
            <span>50 (Warm)</span>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', marginBottom: 4 }}>
            <div style={{ width: 16, height: 16, background: '#ff7f00', marginRight: 8, borderRadius: '2px' }} />
            <span>75 (Hot)</span>
          </div>
          <div style={{ display: 'flex', alignItems: 'center' }}>
            <div style={{ width: 16, height: 16, background: '#ff0000', marginRight: 8, borderRadius: '2px' }} />
            <span>100+ (Very Hot)</span>
          </div>
        </div>
      )}
    </div>
  )
}
