import React, { useEffect, useMemo, useRef, useState } from 'react'
import maplibregl from 'maplibre-gl'
import 'maplibre-gl/dist/maplibre-gl.css'
import RouteBuilder from '../components/RouteBuilder'
import ActivityUpload from '../components/ActivityUpload'
import HeatmapStats from '../components/HeatmapStats'
import { getActivityGeometry, getHeatmapMvtTileUrl } from '../api'

interface HoverFeature {
  maxPopularity?: number
  edgeCount?: number
  avgPopularity?: number
  x?: number
  y?: number
}

export default function MapView() {
  const mapContainer = useRef<HTMLDivElement | null>(null)
  const mapRef = useRef<maplibregl.Map | null>(null)
  const showHeatmapRef = useRef<boolean>(false)
  const [showHeatmap, setShowHeatmap] = useState(false)
  const [zoom, setZoom] = useState(12)
  const [hoveredFeature, setHoveredFeature] = useState<HoverFeature | null>(null)
  const [tooltipPos, setTooltipPos] = useState<{x: number; y: number} | null>(null)

  const [startPoint, setStartPoint] = useState<{ lon: number; lat: number } | null>(null)
  const [endPoint, setEndPoint] = useState<{ lon: number; lat: number } | null>(null)
  const [selectMode, setSelectMode] = useState<'start' | 'end' | null>(null)
  const selectModeRef = useRef<'start' | 'end' | null>(null)

  const showGeoJSONOnMap = (map: maplibregl.Map, geojson: any) => {
    try {
      if (map.getSource('route')) {
        ;(map.getSource('route') as any).setData({
          type: 'FeatureCollection',
          features: [
            {
              type: 'Feature',
              properties: {},
              geometry: geojson
            }
          ]
        })
      }

      if (geojson?.type === 'LineString' && Array.isArray(geojson.coordinates) && geojson.coordinates.length > 0) {
        const coords = geojson.coordinates as [number, number][]
        const bounds = new maplibregl.LngLatBounds(coords[0], coords[0])
        for (const c of coords) bounds.extend(c)
        map.fitBounds(bounds, { padding: 60, duration: 600 })
      }
    } catch (e) {
      console.error('Failed to show geometry on map:', e)
    }
  }

  const startMarkerRef = useRef<maplibregl.Marker | null>(null)
  const endMarkerRef = useRef<maplibregl.Marker | null>(null)

  const baseStyle = useMemo((): maplibregl.StyleSpecification => {
    return {
      version: 8,
      sources: {
        osm: {
          type: 'raster',
          tiles: [
            'https://a.basemaps.cartocdn.com/light_nolabels/{z}/{x}/{y}.png',
            'https://b.basemaps.cartocdn.com/light_nolabels/{z}/{x}/{y}.png',
            'https://c.basemaps.cartocdn.com/light_nolabels/{z}/{x}/{y}.png',
            'https://d.basemaps.cartocdn.com/light_nolabels/{z}/{x}/{y}.png'
          ],
          tileSize: 256,
          attribution:
            '© OpenStreetMap contributors © CARTO'
        }
      },
      layers: [
        {
          id: 'osm',
          type: 'raster',
          source: 'osm'
        }
      ]
    }
  }, [])

  useEffect(() => {
    showHeatmapRef.current = showHeatmap
  }, [showHeatmap])

  useEffect(() => {
    selectModeRef.current = selectMode
  }, [selectMode])

  useEffect(() => {
    if (mapRef.current) return
    mapRef.current = new maplibregl.Map({
      container: mapContainer.current as HTMLDivElement,
      style: baseStyle,
      center: [13.405, 52.52],
      zoom: zoom
    })

    mapRef.current.addControl(new maplibregl.NavigationControl({ visualizePitch: true }), 'top-right')

    mapRef.current.on('load', () => {
      if (!mapRef.current) return

      // Add MVT heatmap source: GET /api/v1/heatmap/mvt/{z}/{x}/{y}
      if (!mapRef.current.getSource('heatmap-mvt')) {
        mapRef.current.addSource('heatmap-mvt', {
          type: 'vector',
          tiles: [getHeatmapMvtTileUrl()],
          minzoom: 0,
          maxzoom: 22
        })

        // Heatmap layer: backend returns points with color_r, color_g, color_b and max_popularity
        mapRef.current.addLayer({
          id: 'heatmap-layer',
          type: 'circle',
          source: 'heatmap-mvt',
          'source-layer': 'heatmap',
          layout: {
            visibility: showHeatmap ? 'visible' : 'none'
          },
          paint: {
            'circle-radius': [
              'interpolate',
              ['linear'],
              ['zoom'],
              10, 3,
              14, 6,
              18, 10
            ],
            'circle-color': [
              'case',
              ['has', 'color_r'],
              ['rgb', ['get', 'color_r'], ['get', 'color_g'], ['get', 'color_b']],
              [
                'interpolate',
                ['linear'],
                ['coalesce', ['get', 'max_popularity'], 0],
                0, '#0000ff',
                25, '#00ffff',
                50, '#ffff00',
                75, '#ff7f00',
                100, '#ff0000'
              ]
            ] as maplibregl.ExpressionSpecification,
            'circle-opacity': 0.75,
            'circle-stroke-width': 0.5,
            'circle-stroke-color': 'rgba(255,255,255,0.5)'
          }
        })

        // Hover handlers for tooltip
        mapRef.current.on('mousemove', 'heatmap-layer', (e) => {
          if (e.features && e.features.length > 0) {
            const feature = e.features[0];
            const props = feature.properties || {};
            setHoveredFeature({
              maxPopularity: parseInt(props.max_popularity) || 0,
              edgeCount: parseInt(props.edge_count) || 0,
              avgPopularity: parseFloat(props.avg_popularity) || 0,
              x: e.originalEvent.clientX || 0,
              y: e.originalEvent.clientY || 0
            });
            setTooltipPos({
              x: e.originalEvent.clientX || 0,
              y: e.originalEvent.clientY || 0
            });
          }
        })

        mapRef.current.on('mouseleave', 'heatmap-layer', () => {
          setHoveredFeature(null);
          setTooltipPos(null);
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

        // Casing (underlay) for better contrast
        mapRef.current.addLayer({
          id: 'route-line-casing',
          type: 'line',
          source: 'route',
          layout: {
            'line-join': 'round',
            'line-cap': 'round'
          },
          paint: {
            'line-color': 'rgba(15, 23, 42, 0.55)',
            'line-width': 6,
            'line-opacity': 0.9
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
            'line-color': '#2563eb',
            'line-width': 4,
            'line-opacity': 0.9
          }
        })
      }
    })

    mapRef.current.on('click', (e) => {
      if (!mapRef.current) return
      const mode = selectModeRef.current
      if (mode === null) return

      const lon = e.lngLat.lng
      const lat = e.lngLat.lat

      if (mode === 'start') {
        setStartPoint({ lon, lat })
        if (startMarkerRef.current) startMarkerRef.current.remove()
        startMarkerRef.current = new maplibregl.Marker({ color: '#16a34a' })
          .setLngLat([lon, lat])
          .addTo(mapRef.current)
      }

      if (mode === 'end') {
        setEndPoint({ lon, lat })
        if (endMarkerRef.current) endMarkerRef.current.remove()
        endMarkerRef.current = new maplibregl.Marker({ color: '#ef4444' })
          .setLngLat([lon, lat])
          .addTo(mapRef.current)
      }

      setSelectMode(null)
    })

    const handleZoom = () => {
      const currentZoom = mapRef.current?.getZoom() ?? 12
      setZoom(currentZoom)
      
      // Auto-hide heatmap when zoom is too low (< 9) for performance
      if (showHeatmapRef.current && currentZoom < 9) {
        setShowHeatmap(false)
        if (mapRef.current?.getLayer('heatmap-layer')) {
          mapRef.current.setLayoutProperty('heatmap-layer', 'visibility', 'none')
        }
      }
    }

    mapRef.current.on('zoom', handleZoom)

    return () => {
      mapRef.current?.off('zoom', handleZoom)
      mapRef.current?.remove()
      mapRef.current = null
    }
  }, [])

  return (
    <div className="ft-layout">
      {showHeatmap && <HeatmapStats visible={showHeatmap} />}

      <div className="ft-panel">
        <div className="ft-panel-scroll">
          <div className="ft-card ft-card--tight">
            <div className="ft-row ft-row--between">
              <div className="ft-muted">Heatmap</div>
              <label className="ft-switch" style={{ opacity: zoom < 9 ? 0.6 : 1 }}>
                <input
                  type="checkbox"
                  checked={showHeatmap}
                  onChange={(e) => {
                    if (zoom >= 9) {
                      setShowHeatmap(e.target.checked)
                      if (mapRef.current?.getLayer('heatmap-layer')) {
                        mapRef.current.setLayoutProperty('heatmap-layer', 'visibility', e.target.checked ? 'visible' : 'none')
                      }
                    }
                  }}
                  disabled={zoom < 9}
                />
                <span>Show</span>
              </label>
            </div>
            <div className="ft-help">{zoom < 9 ? 'Zoom to 9+ to enable heatmap' : `Zoom: ${zoom.toFixed(0)}`}</div>
          </div>

          <div className="ft-card">
            <ActivityUpload
              onSelectActivity={async (activity) => {
                const map = mapRef.current
                if (!map) return
                try {
                  const resp = await getActivityGeometry(activity.id)
                  const geo = resp?.geometry
                  if (geo) {
                    showGeoJSONOnMap(map, geo)
                  }
                } catch (e) {
                  console.error('Failed to load activity geometry:', e)
                }
              }}
            />
          </div>
        </div>

        <div className="ft-panel-footer">
          <RouteBuilder
            mapRef={mapRef}
            startPoint={startPoint}
            endPoint={endPoint}
            selectMode={selectMode}
            onSelectModeChange={setSelectMode}
            onReset={() => {
              setStartPoint(null)
              setEndPoint(null)
              setSelectMode(null)
              if (startMarkerRef.current) {
                startMarkerRef.current.remove()
                startMarkerRef.current = null
              }
              if (endMarkerRef.current) {
                endMarkerRef.current.remove()
                endMarkerRef.current = null
              }

              const map = mapRef.current
              if (map?.getSource('route')) {
                // @ts-ignore
                ;(map.getSource('route') as any).setData({ type: 'FeatureCollection', features: [] })
              }
            }}
          />
        </div>
      </div>

      <div className="ft-map" ref={mapContainer} />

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

      {hoveredFeature && tooltipPos && (
        <div style={{
          position: 'fixed',
          left: tooltipPos.x + 10,
          top: tooltipPos.y - 10,
          background: 'rgba(0, 0, 0, 0.85)',
          color: 'white',
          padding: '8px 12px',
          borderRadius: '4px',
          fontSize: '12px',
          zIndex: 1000,
          pointerEvents: 'none',
          whiteSpace: 'nowrap',
          boxShadow: '0 2px 6px rgba(0,0,0,0.3)'
        }}>
          <div><strong>Tile Heatmap Data</strong></div>
          <div style={{ marginTop: 4, fontSize: '11px' }}>
            Max Popularity: <strong>{hoveredFeature.maxPopularity}</strong>
          </div>
          <div>
            Avg Popularity: <strong>{hoveredFeature.avgPopularity.toFixed(1)}</strong>
          </div>
          <div>
            Edge Count: <strong>{hoveredFeature.edgeCount}</strong>
          </div>
        </div>
      )}
    </div>
  )
}
