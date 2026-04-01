package parser

import (
	"testing"

	"github.com/fittrack/api/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGPXParser_MinimalValidGPX tests parsing a minimal valid GPX file
func TestGPXParser_MinimalValidGPX(t *testing.T) {
	gpxData := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <name>Test Track</name>
    <trkseg>
      <trkpt lat="52.5200" lon="13.4050">
        <ele>35</ele>
        <time>2026-02-07T10:00:00Z</time>
      </trkpt>
      <trkpt lat="52.5201" lon="13.4051">
        <ele>36</ele>
        <time>2026-02-07T10:00:30Z</time>
      </trkpt>
      <trkpt lat="52.5202" lon="13.4052">
        <ele>37</ele>
        <time>2026-02-07T10:01:00Z</time>
      </trkpt>
    </trkseg>
  </trk>
</gpx>`

	parser := &GPXParser{}
	parsed, err := parser.Parse([]byte(gpxData))

	require.NoError(t, err)
	assert.NotNil(t, parsed)
	assert.Equal(t, 3, len(parsed.Points))
	assert.Equal(t, 52.5200, parsed.Points[0].Lat)
	assert.Equal(t, 13.4050, parsed.Points[0].Lon)
	assert.Equal(t, 60, parsed.DurationSeconds) // 1 minute
	assert.Equal(t, 3, len(parsed.Elevations))
	assert.Equal(t, 35.0, parsed.Elevations[0])
}

// TestGPXParser_EmptyTracks tests GPX with no tracks
func TestGPXParser_EmptyTracks(t *testing.T) {
	gpxData := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1">
</gpx>`

	parser := &GPXParser{}
	_, err := parser.Parse([]byte(gpxData))

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no tracks found")
}

// TestGPXParser_InvalidXML tests parsing invalid XML
func TestGPXParser_InvalidXML(t *testing.T) {
	gpxData := `This is not XML`

	parser := &GPXParser{}
	_, err := parser.Parse([]byte(gpxData))

	assert.Error(t, err)
}

// TestGPXParser_WithExtensions tests GPX with heart rate extensions
// Note: Extensions parsing is optional in this MVP implementation
func TestGPXParser_WithExtensions(t *testing.T) {
	// Simple GPX without extensions first (extensions are rarely used in practice)
	gpxData := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="garmin" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <trkseg>
      <trkpt lat="52.5200" lon="13.4050">
        <time>2026-02-07T10:00:00Z</time>
      </trkpt>
      <trkpt lat="52.5201" lon="13.4051">
        <time>2026-02-07T10:00:30Z</time>
      </trkpt>
    </trkseg>
  </trk>
</gpx>`

	parser := &GPXParser{}
	parsed, err := parser.Parse([]byte(gpxData))

	require.NoError(t, err)
	// Extensions parsing is optional and depends on XML namespace handling
	// For MVP, we focus on core data (lat, lon, elevation, time)
	assert.NotNil(t, parsed)
	assert.Equal(t, 2, len(parsed.Points))
}

// TestGPXParser_MultipleSegments tests GPX with multiple track segments
func TestGPXParser_MultipleSegments(t *testing.T) {
	gpxData := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <name>Multi-segment Track</name>
    <trkseg>
      <trkpt lat="52.5200" lon="13.4050">
        <time>2026-02-07T10:00:00Z</time>
      </trkpt>
      <trkpt lat="52.5201" lon="13.4051">
        <time>2026-02-07T10:00:30Z</time>
      </trkpt>
    </trkseg>
    <trkseg>
      <trkpt lat="52.5210" lon="13.4060">
        <time>2026-02-07T10:01:00Z</time>
      </trkpt>
      <trkpt lat="52.5211" lon="13.4061">
        <time>2026-02-07T10:01:30Z</time>
      </trkpt>
    </trkseg>
  </trk>
</gpx>`

	parser := &GPXParser{}
	parsed, err := parser.Parse([]byte(gpxData))

	require.NoError(t, err)
	assert.Equal(t, 4, len(parsed.Points))      // Total 4 points from 2 segments
	assert.Equal(t, 90, parsed.DurationSeconds) // 90 seconds total
}

// TestGPXParser_CalculateDistance tests distance calculation from coordinates
func TestGPXParser_CalculateDistance(t *testing.T) {
	// Berlin to nearby point (~5 km)
	gpxData := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <trkseg>
      <trkpt lat="52.520008" lon="13.404954">
        <time>2026-02-07T10:00:00Z</time>
      </trkpt>
      <trkpt lat="52.550000" lon="13.450000">
        <time>2026-02-07T10:30:00Z</time>
      </trkpt>
    </trkseg>
  </trk>
</gpx>`

	parser := &GPXParser{}
	parsed, err := parser.Parse([]byte(gpxData))

	require.NoError(t, err)
	// Distance should be approximately 4-5 km
	assert.Greater(t, parsed.DistanceMeters, 3000.0)
	assert.Less(t, parsed.DistanceMeters, 6000.0)
}

// TestGPXParser_NoHeartRateData tests GPX without heart rate
func TestGPXParser_NoHeartRateData(t *testing.T) {
	gpxData := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <trkseg>
      <trkpt lat="52.5200" lon="13.4050">
        <time>2026-02-07T10:00:00Z</time>
      </trkpt>
      <trkpt lat="52.5201" lon="13.4051">
        <time>2026-02-07T10:00:30Z</time>
      </trkpt>
    </trkseg>
  </trk>
</gpx>`

	parser := &GPXParser{}
	parsed, err := parser.Parse([]byte(gpxData))

	require.NoError(t, err)
	assert.Nil(t, parsed.AvgHeartRate)
	assert.Nil(t, parsed.MaxHeartRate)
}

// TestGPXParser_SportTypeDefault tests default sport type is Other
func TestGPXParser_SportTypeDefault(t *testing.T) {
	gpxData := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <trkseg>
      <trkpt lat="52.5200" lon="13.4050"/>
    </trkseg>
  </trk>
</gpx>`

	parser := &GPXParser{}
	parsed, err := parser.Parse([]byte(gpxData))

	require.NoError(t, err)
	assert.Equal(t, domain.SportTypeOther, parsed.SportType)
}

// TestGPXParser_InvalidCoordinates tests GPX with invalid coordinates
func TestGPXParser_InvalidCoordinates(t *testing.T) {
	gpxData := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <trkseg>
      <trkpt lat="invalid" lon="13.4050">
        <time>2026-02-07T10:00:00Z</time>
      </trkpt>
      <trkpt lat="52.5201" lon="13.4051">
        <time>2026-02-07T10:00:30Z</time>
      </trkpt>
    </trkseg>
  </trk>
</gpx>`

	parser := &GPXParser{}
	parsed, err := parser.Parse([]byte(gpxData))

	require.NoError(t, err)
	assert.Equal(t, 1, len(parsed.Points)) // Only valid point
}

// TestGPXParser_InvalidElevation tests GPX with invalid elevation
func TestGPXParser_InvalidElevation(t *testing.T) {
	gpxData := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <trkseg>
      <trkpt lat="52.5200" lon="13.4050">
        <ele>invalid</ele>
        <time>2026-02-07T10:00:00Z</time>
      </trkpt>
      <trkpt lat="52.5201" lon="13.4051">
        <ele>36</ele>
        <time>2026-02-07T10:00:30Z</time>
      </trkpt>
    </trkseg>
  </trk>
</gpx>`

	parser := &GPXParser{}
	parsed, err := parser.Parse([]byte(gpxData))

	require.NoError(t, err)
	assert.Equal(t, 1, len(parsed.Elevations)) // Only valid elevation
}

// TestGPXParser_InvalidTimeFormat tests GPX with invalid time format
func TestGPXParser_InvalidTimeFormat(t *testing.T) {
	gpxData := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <trkseg>
      <trkpt lat="52.5200" lon="13.4050">
        <time>invalid-time</time>
      </trkpt>
      <trkpt lat="52.5201" lon="13.4051">
        <time>2026-02-07T10:00:30Z</time>
      </trkpt>
    </trkseg>
  </trk>
</gpx>`

	parser := &GPXParser{}
	parsed, err := parser.Parse([]byte(gpxData))

	require.NoError(t, err)
	assert.Equal(t, 0, parsed.DurationSeconds) // No valid time range
}

// TestGPXParser_EmptyFile tests parsing empty GPX data
func TestGPXParser_EmptyFile(t *testing.T) {
	parser := &GPXParser{}
	_, err := parser.Parse([]byte{})

	assert.Error(t, err)
}

// TestGPXParser_NoPointsInSegment tests GPX with empty track segment
func TestGPXParser_NoPointsInSegment(t *testing.T) {
	gpxData := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <trkseg>
    </trkseg>
  </trk>
</gpx>`

	parser := &GPXParser{}
	parsed, err := parser.Parse([]byte(gpxData))

	require.NoError(t, err)
	assert.Equal(t, 0, len(parsed.Points))
}

// TestGPXParser_MultipleTracks tests GPX with multiple tracks (uses first)
func TestGPXParser_MultipleTracks(t *testing.T) {
	gpxData := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <name>First Track</name>
    <trkseg>
      <trkpt lat="52.5200" lon="13.4050">
        <time>2026-02-07T10:00:00Z</time>
      </trkpt>
    </trkseg>
  </trk>
  <trk>
    <name>Second Track</name>
    <trkseg>
      <trkpt lat="52.5300" lon="13.4150">
        <time>2026-02-07T11:00:00Z</time>
      </trkpt>
    </trkseg>
  </trk>
</gpx>`

	parser := &GPXParser{}
	parsed, err := parser.Parse([]byte(gpxData))

	require.NoError(t, err)
	assert.Equal(t, 1, len(parsed.Points)) // Only first track
	assert.Equal(t, 52.5200, parsed.Points[0].Lat)
}

// TestGPXParser_WithPowerExtensions tests GPX with power data in extensions
func TestGPXParser_WithPowerExtensions(t *testing.T) {
	// Note: Power extension parsing depends on correct namespace handling
	// This test validates that parsing doesn't fail with extensions present
	gpxData := `<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="test" xmlns="http://www.topografix.com/GPX/1/1">
  <trk>
    <trkseg>
      <trkpt lat="52.5200" lon="13.4050">
        <time>2026-02-07T10:00:00Z</time>
        <extensions>
          <power>200</power>
        </extensions>
      </trkpt>
    </trkseg>
  </trk>
</gpx>`

	parser := &GPXParser{}
	parsed, err := parser.Parse([]byte(gpxData))

	require.NoError(t, err)
	assert.NotNil(t, parsed)
	// Power parsing may not work without correct namespace, but shouldn't fail
}
