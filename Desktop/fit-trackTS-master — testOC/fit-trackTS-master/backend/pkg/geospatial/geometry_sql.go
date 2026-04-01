package geospatial

import (
	"fmt"
	"strings"
)

// PointsToPostGISLineStringSQL generates SQL to create a PostGIS LINESTRING from points
// Returns SQL expression: ST_SetSRID(ST_MakeLine(ARRAY[...]), 4326)
func PointsToPostGISLineStringSQL(points []Point) (string, error) {
	if len(points) < 2 {
		return "", fmt.Errorf("at least 2 points required for LINESTRING, got %d", len(points))
	}

	var pointSQLs []string
	for _, p := range points {
		pointSQLs = append(pointSQLs, fmt.Sprintf("ST_MakePoint(%.10f, %.10f)", p.Lon, p.Lat))
	}

	sql := fmt.Sprintf(
		"ST_SetSRID(ST_MakeLine(ARRAY[%s]), 4326)",
		strings.Join(pointSQLs, ", "),
	)

	return sql, nil
}
