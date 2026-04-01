package geospatial

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLngLatToTileCoord(t *testing.T) {
	tests := []struct {
		name     string
		lng      float64
		lat      float64
		z        int
		expected TileCoord
	}{
		{
			name:     "equator prime meridian z0",
			lng:      0,
			lat:      0,
			z:        0,
			expected: TileCoord{Z: 0, X: 0, Y: 0},
		},
		{
			name:     "equator prime meridian z1",
			lng:      0,
			lat:      0,
			z:        1,
			expected: TileCoord{Z: 1, X: 1, Y: 1},
		},
		{
			name:     "new york approximate z10",
			lng:      -74.006,
			lat:      40.7128,
			z:        10,
			expected: TileCoord{Z: 10, X: 301, Y: 385},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			coord := LngLatToTileCoord(tt.lng, tt.lat, tt.z)
			assert.Equal(t, tt.expected.Z, coord.Z)
			assert.Equal(t, tt.expected.X, coord.X)
			assert.Equal(t, tt.expected.Y, coord.Y)
		})
	}
}

func TestTileCoordToLatLng(t *testing.T) {
	tile := TileCoord{Z: 10, X: 301, Y: 385}
	lng, lat := TileCoordToLatLng(tile)
	assert.InDelta(t, -74.1796875, lng, 0.01)
	assert.InDelta(t, 40.713955826286046, lat, 0.01)
}

func TestTileCoordToBounds(t *testing.T) {
	tile := TileCoord{Z: 0, X: 0, Y: 0}
	bounds := TileCoordToBounds(tile)
	assert.InDelta(t, -180.0, bounds.MinLng, 0.01)
	assert.InDelta(t, 180.0, bounds.MaxLng, 0.01)
	assert.InDelta(t, -85.05, bounds.MinLat, 0.01)
	assert.InDelta(t, 85.05, bounds.MaxLat, 0.01)
}

func TestLatLngToTilePixels(t *testing.T) {
	tile := TileCoord{Z: 0, X: 0, Y: 0}
	extent := 256

	x, y := LatLngToTilePixels(0, 0, tile, extent)
	assert.Equal(t, 128, x)
	assert.Equal(t, 128, y)

	x, y = LatLngToTilePixels(-180, 85, tile, extent)
	assert.Equal(t, 0, x)
	assert.Equal(t, 0, y)
}

func TestEncodeLineString(t *testing.T) {
	tile := TileCoord{Z: 0, X: 0, Y: 0}
	extent := 256

	t.Run("empty points", func(t *testing.T) {
		encoded := EncodeLineString([]Point{}, tile, extent)
		assert.Empty(t, encoded)
	})

	t.Run("single point", func(t *testing.T) {
		points := []Point{{Lon: 0, Lat: 0}}
		encoded := EncodeLineString(points, tile, extent)
		assert.Len(t, encoded, 1)
		assert.Len(t, encoded[0], 2)
	})

	t.Run("two points", func(t *testing.T) {
		points := []Point{
			{Lon: 0, Lat: 0},
			{Lon: 10, Lat: 10},
		}
		encoded := EncodeLineString(points, tile, extent)
		assert.Len(t, encoded, 2)
	})
}

func TestEncodePointGeometry(t *testing.T) {
	tile := TileCoord{Z: 0, X: 0, Y: 0}
	extent := 256

	encoded := EncodePointGeometry(0, 0, tile, extent)
	assert.Len(t, encoded, 1)
	assert.Len(t, encoded[0], 2)
}

func TestZigZagEncode(t *testing.T) {
	tests := []struct {
		name     string
		value    int32
		expected uint32
	}{
		{"zero", 0, 0},
		{"positive 1", 1, 2},
		{"negative 1", -1, 1},
		{"positive 2", 2, 4},
		{"negative 2", -2, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ZigZagEncode(tt.value)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestZigZagDecode(t *testing.T) {
	tests := []struct {
		name     string
		value    uint32
		expected int32
	}{
		{"zero", 0, 0},
		{"one", 1, -1},
		{"two", 2, 1},
		{"three", 3, -2},
		{"four", 4, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ZigZagDecode(tt.value)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEncodeVarint(t *testing.T) {
	tests := []struct {
		name     string
		value    uint32
		expected []byte
	}{
		{"zero", 0, []byte{0}},
		{"one", 1, []byte{1}},
		{"127", 127, []byte{127}},
		{"128", 128, []byte{0x80, 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := EncodeVarint(tt.value)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEncodeFieldHeader(t *testing.T) {
	tests := []struct {
		name     string
		tag      int
		wireType int
		expected []byte
	}{
		{"field 1 varint", 1, 0, []byte{8}},
		{"field 3 length", 3, 2, []byte{26}},
		{"field 4 varint", 4, 0, []byte{32}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := EncodeFieldHeader(tt.tag, tt.wireType)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEncodeGeoFeature(t *testing.T) {
	feature := &MVTFeature{
		ID:   1,
		Type: 2,
		Geometry: [][]int32{
			{10, 20, 30},
		},
	}

	encoded := EncodeGeoFeature(feature)
	assert.NotEmpty(t, encoded)
}

func TestGenerateSimpleMVTTile(t *testing.T) {
	features := []*MVTFeature{
		{ID: 1, Type: 2, Geometry: [][]int32{{10, 20}}},
		{ID: 2, Type: 2, Geometry: [][]int32{{30, 40}}},
	}

	tile := GenerateSimpleMVTTile(features, "test")
	assert.Equal(t, 2, tile.Version)
	assert.Len(t, tile.Layers, 1)
	assert.Equal(t, "test", tile.Layers[0].Name)
	assert.Len(t, tile.Layers[0].Features, 2)
	assert.NotEmpty(t, tile.RawBytes)
}

func TestQuantizeCoordinate(t *testing.T) {
	tests := []struct {
		name     string
		value    int
		extent   int
		expected int
	}{
		{"zero", 0, 256, 0},
		{"extent 256", 256, 256, 4096},
		{"half extent", 128, 256, 2048},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := QuantizeCoordinate(tt.value, tt.extent)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDequantizeCoordinate(t *testing.T) {
	tests := []struct {
		name     string
		value    int
		extent   int
		expected int
	}{
		{"zero", 0, 256, 0},
		{"4096", 4096, 256, 256},
		{"2048", 2048, 256, 128},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DequantizeCoordinate(tt.value, tt.extent)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEncodePopularityColor(t *testing.T) {
	tests := []struct {
		name     string
		score    int
		maxScore int
		r        uint8
		g        uint8
		b        uint8
	}{
		{"zero score", 0, 100, 0, 255, 0},
		{"max score", 100, 100, 255, 0, 0},
		{"half score", 50, 100, 127, 127, 0},
		{"zero max", 0, 0, 0, 255, 0},
		{"over max", 150, 100, 255, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, g, b := EncodePopularityColor(tt.score, tt.maxScore)
			assert.Equal(t, tt.r, r)
			assert.Equal(t, tt.g, g)
			assert.Equal(t, tt.b, b)
		})
	}
}
