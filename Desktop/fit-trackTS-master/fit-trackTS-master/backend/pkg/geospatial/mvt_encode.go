package geospatial

import (
	"fmt"

	vector_tile "github.com/paulmach/go.vector_tile"
)

const (
	// MVT command IDs (Mapbox Vector Tile spec 4.3.2)
	cmdMoveTo    = 1
	cmdLineTo    = 2
	cmdClosePath = 7
	// Extent for tile coordinate system (0..extent-1)
	defaultExtent = 4096
)

// EncodeMVTTile produces a valid Mapbox Vector Tile (MVT) from heatmap features.
// The result can be consumed by MapLibre and other MVT clients.
func EncodeMVTTile(features []*MVTFeature, layerName string) ([]byte, error) {
	if len(features) == 0 {
		// Empty tile: single layer with no features (valid MVT)
		layer := &vector_tile.Tile_Layer{
			Version: uint32Ptr(2),
			Name:    stringPtr(layerName),
			Keys:    []string{},
			Values:  []*vector_tile.Tile_Value{},
			Extent:  uint32Ptr(defaultExtent),
		}
		tile := &vector_tile.Tile{Layers: []*vector_tile.Tile_Layer{layer}}
		return vector_tile.Encode(tile)
	}

	// Build global key/value dictionary for the layer from all feature tags
	keyIndex := make(map[string]uint32)
	valueList := make([]*vector_tile.Tile_Value, 0)
	valueIndex := make(map[string]uint32) // value fingerprint -> index

	for _, f := range features {
		for k, v := range f.Tags {
			if _, ok := keyIndex[k]; !ok {
				keyIndex[k] = uint32(len(keyIndex))
			}
			fp := valueFingerprint(v)
			if _, ok := valueIndex[fp]; !ok {
				idx := uint32(len(valueList))
				valueList = append(valueList, toTileValue(v))
				valueIndex[fp] = idx
			}
		}
	}

	keys := make([]string, len(keyIndex))
	for k, i := range keyIndex {
		keys[i] = k
	}

	layerFeatures := make([]*vector_tile.Tile_Feature, 0, len(features))
	for _, f := range features {
		vf, err := featureToVectorTile(f, keyIndex, valueIndex, valueList)
		if err != nil {
			return nil, err
		}
		layerFeatures = append(layerFeatures, vf)
	}

	layer := &vector_tile.Tile_Layer{
		Version:  uint32Ptr(2),
		Name:     stringPtr(layerName),
		Keys:     keys,
		Values:   valueList,
		Extent:   uint32Ptr(defaultExtent),
		Features: layerFeatures,
	}
	tile := &vector_tile.Tile{Layers: []*vector_tile.Tile_Layer{layer}}
	return vector_tile.Encode(tile)
}

func featureToVectorTile(f *MVTFeature, keyIndex map[string]uint32, valueIndex map[string]uint32, valueList []*vector_tile.Tile_Value) (*vector_tile.Tile_Feature, error) {
	// Tags: alternating key_index, value_index
	tags := make([]uint32, 0, len(f.Tags)*2)
	for k, v := range f.Tags {
		ki, ok := keyIndex[k]
		if !ok {
			continue
		}
		fp := valueFingerprint(v)
		vi, ok := valueIndex[fp]
		if !ok {
			continue
		}
		tags = append(tags, ki, vi)
	}

	// Geometry: MVT command stream
	// For Point (type 1): MoveTo(1, x, y) -> [9, zigzag(x), zigzag(y)]
	geom := encodeGeometry(f.Geometry, f.Type)
	if geom == nil {
		return nil, fmt.Errorf("empty geometry for feature %d", f.ID)
	}

	geomType := vector_tile.Tile_POINT
	switch f.Type {
	case 1:
		geomType = vector_tile.Tile_POINT
	case 2:
		geomType = vector_tile.Tile_LINESTRING
	case 3:
		geomType = vector_tile.Tile_POLYGON
	default:
		geomType = vector_tile.Tile_POINT
	}

	id := uint64(f.ID)
	if id == 0 {
		id = 1
	}
	return &vector_tile.Tile_Feature{
		Id:       &id,
		Tags:     tags,
		Type:     &geomType,
		Geometry: geom,
	}, nil
}

// encodeGeometry converts our geometry (tile pixel coords, delta-encoded per ring) to MVT geometry commands.
// MVT spec: CommandInteger = (id & 0x7) | (count << 3). Parameters are zigzag-encoded deltas.
func encodeGeometry(rings [][]int32, geomType int) []uint32 {
	if len(rings) == 0 {
		return nil
	}
	out := make([]uint32, 0)
	if geomType == 1 {
		// Point: single ring with single point -> MoveTo(1, x, y)
		ring := rings[0]
		if len(ring) < 2 {
			return nil
		}
		x, y := ring[0], ring[1]
		cmd := uint32(cmdMoveTo | (1 << 3)) // MoveTo, count=1
		out = append(out, cmd, ZigZagEncode(x), ZigZagEncode(y))
		return out
	}
	// LineString or Polygon: first ring = MoveTo + LineTo(s); optional ClosePath
	var cursorX, cursorY int32
	for ri, ring := range rings {
		if len(ring) < 2 {
			continue
		}
		// MoveTo first point
		dx, dy := ring[0]-cursorX, ring[1]-cursorY
		cursorX, cursorY = ring[0], ring[1]
		out = append(out, uint32(cmdMoveTo|(1<<3)), ZigZagEncode(dx), ZigZagEncode(dy))
		// LineTo remaining points
		for i := 2; i < len(ring); i += 2 {
			if i+1 >= len(ring) {
				break
			}
			dx := ring[i] - cursorX
			dy := ring[i+1] - cursorY
			cursorX, cursorY = ring[i], ring[i+1]
			out = append(out, uint32(cmdLineTo|(1<<3)), ZigZagEncode(dx), ZigZagEncode(dy))
		}
		if geomType == 3 {
			out = append(out, uint32(cmdClosePath|(1<<3))) // ClosePath, count=1
		}
		_ = ri
	}
	return out
}

func toTileValue(v interface{}) *vector_tile.Tile_Value {
	switch val := v.(type) {
	case string:
		return &vector_tile.Tile_Value{StringValue: &val}
	case float64:
		f := float32(val)
		return &vector_tile.Tile_Value{FloatValue: &f}
	case float32:
		return &vector_tile.Tile_Value{FloatValue: &val}
	case int:
		i := int64(val)
		return &vector_tile.Tile_Value{IntValue: &i}
	case int64:
		return &vector_tile.Tile_Value{IntValue: &val}
	case int32:
		i := int64(val)
		return &vector_tile.Tile_Value{IntValue: &i}
	case uint8:
		u := uint64(val)
		return &vector_tile.Tile_Value{UintValue: &u}
	case bool:
		return &vector_tile.Tile_Value{BoolValue: &val}
	default:
		s := fmt.Sprint(v)
		return &vector_tile.Tile_Value{StringValue: &s}
	}
}

func valueFingerprint(v interface{}) string {
	return fmt.Sprintf("%T:%v", v, v)
}

func uint32Ptr(u uint32) *uint32 { return &u }
func stringPtr(s string) *string { return &s }
