package geospatial

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEncodeMVTTile(t *testing.T) {
	t.Run("empty features", func(t *testing.T) {
		data, err := EncodeMVTTile([]*MVTFeature{}, "test")
		assert.NoError(t, err)
		assert.NotEmpty(t, data)
	})

	t.Run("single point feature", func(t *testing.T) {
		features := []*MVTFeature{{
			ID:       1,
			Type:     1,
			Tags:     map[string]interface{}{"popularity": 100},
			Geometry: [][]int32{{100, 200}},
		}}
		data, err := EncodeMVTTile(features, "heatmap")
		assert.NoError(t, err)
		assert.NotEmpty(t, data)
	})

	t.Run("linestring feature", func(t *testing.T) {
		features := []*MVTFeature{{
			ID:       2,
			Type:     2,
			Geometry: [][]int32{{100, 200, 300, 400}},
		}}
		data, err := EncodeMVTTile(features, "heatmap")
		assert.NoError(t, err)
		assert.NotEmpty(t, data)
	})
}

func TestEncodeGeometry(t *testing.T) {
	t.Run("empty rings", func(t *testing.T) {
		geom := encodeGeometry([][]int32{}, 1)
		assert.Nil(t, geom)
	})

	t.Run("point geometry", func(t *testing.T) {
		geom := encodeGeometry([][]int32{{10, 20}}, 1)
		assert.Len(t, geom, 3)
	})

	t.Run("linestring geometry", func(t *testing.T) {
		geom := encodeGeometry([][]int32{{10, 20, 30, 40}}, 2)
		assert.NotEmpty(t, geom)
	})

	t.Run("empty ring", func(t *testing.T) {
		geom := encodeGeometry([][]int32{{}}, 2)
		assert.Empty(t, geom)
	})
}

func TestToTileValue(t *testing.T) {
	t.Run("string", func(t *testing.T) {
		v := toTileValue("test")
		assert.NotNil(t, v.StringValue)
		assert.Equal(t, "test", *v.StringValue)
	})

	t.Run("int", func(t *testing.T) {
		v := toTileValue(42)
		assert.NotNil(t, v.IntValue)
		assert.Equal(t, int64(42), *v.IntValue)
	})

	t.Run("float64", func(t *testing.T) {
		v := toTileValue(3.14)
		assert.NotNil(t, v.FloatValue)
	})

	t.Run("bool", func(t *testing.T) {
		v := toTileValue(true)
		assert.NotNil(t, v.BoolValue)
		assert.True(t, *v.BoolValue)
	})
}
