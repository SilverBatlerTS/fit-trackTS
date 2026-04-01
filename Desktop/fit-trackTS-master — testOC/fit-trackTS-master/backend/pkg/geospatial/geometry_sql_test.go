package geospatial

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPointsToPostGISLineStringSQL(t *testing.T) {
	t.Run("insufficient points", func(t *testing.T) {
		_, err := PointsToPostGISLineStringSQL([]Point{{0, 0}})
		assert.Error(t, err)
	})

	t.Run("two points", func(t *testing.T) {
		points := []Point{{0, 0}, {1, 1}}
		sql, err := PointsToPostGISLineStringSQL(points)
		assert.NoError(t, err)
		assert.Contains(t, sql, "ST_SetSRID")
		assert.Contains(t, sql, "ST_MakeLine")
		assert.Contains(t, sql, "ST_MakePoint(0.0000000000, 0.0000000000)")
		assert.Contains(t, sql, "ST_MakePoint(1.0000000000, 1.0000000000)")
	})

	t.Run("three points", func(t *testing.T) {
		points := []Point{{0, 0}, {1, 1}, {2, 2}}
		sql, err := PointsToPostGISLineStringSQL(points)
		assert.NoError(t, err)
		assert.Contains(t, sql, "4326")
	})
}
