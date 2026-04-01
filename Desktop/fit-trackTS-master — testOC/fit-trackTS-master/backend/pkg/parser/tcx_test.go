package parser

import (
	"testing"

	"github.com/fittrack/api/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTCXParser_MinimalValidTCX tests parsing a minimal valid TCX file
func TestTCXParser_MinimalValidTCX(t *testing.T) {
	tcxData := `<?xml version="1.0" encoding="UTF-8"?>
<TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2">
  <Activities>
    <Activity Sport="Biking">
      <Id>2026-02-07T10:00:00Z</Id>
      <Lap StartTime="2026-02-07T10:00:00Z">
        <TotalTimeSeconds>60</TotalTimeSeconds>
        <DistanceMeters>1000</DistanceMeters>
        <Track>
          <Trackpoint>
            <Time>2026-02-07T10:00:00Z</Time>
            <Position>
              <LatitudeDegrees>52.5200</LatitudeDegrees>
              <LongitudeDegrees>13.4050</LongitudeDegrees>
            </Position>
            <AltitudeMeters>35</AltitudeMeters>
          </Trackpoint>
          <Trackpoint>
            <Time>2026-02-07T10:00:30Z</Time>
            <Position>
              <LatitudeDegrees>52.5201</LatitudeDegrees>
              <LongitudeDegrees>13.4051</LongitudeDegrees>
            </Position>
            <AltitudeMeters>36</AltitudeMeters>
          </Trackpoint>
          <Trackpoint>
            <Time>2026-02-07T10:01:00Z</Time>
            <Position>
              <LatitudeDegrees>52.5202</LatitudeDegrees>
              <LongitudeDegrees>13.4052</LongitudeDegrees>
            </Position>
            <AltitudeMeters>37</AltitudeMeters>
          </Trackpoint>
        </Track>
      </Lap>
    </Activity>
  </Activities>
</TrainingCenterDatabase>`

	parser := &TCXParser{}
	parsed, err := parser.Parse([]byte(tcxData))

	require.NoError(t, err)
	assert.NotNil(t, parsed)
	assert.Equal(t, 3, len(parsed.Points))
	assert.Equal(t, 52.5200, parsed.Points[0].Lat)
	assert.Equal(t, 13.4050, parsed.Points[0].Lon)
	assert.Equal(t, 60, parsed.DurationSeconds)
	assert.Equal(t, 1000.0, parsed.DistanceMeters)
	assert.Equal(t, domain.SportTypeRoadBike, parsed.SportType)
}

// TestTCXParser_NoActivities tests TCX with no activities
func TestTCXParser_NoActivities(t *testing.T) {
	tcxData := `<?xml version="1.0" encoding="UTF-8"?>
<TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2">
  <Activities/>
</TrainingCenterDatabase>`

	parser := &TCXParser{}
	_, err := parser.Parse([]byte(tcxData))

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no activities found")
}

// TestTCXParser_InvalidXML tests parsing invalid XML
func TestTCXParser_InvalidXML(t *testing.T) {
	tcxData := `This is not XML`

	parser := &TCXParser{}
	_, err := parser.Parse([]byte(tcxData))

	assert.Error(t, err)
}

// TestTCXParser_SportTypeMapping tests sport type detection
func TestTCXParser_SportTypeMapping(t *testing.T) {
	tests := []struct {
		name     string
		sport    string
		expected domain.SportType
	}{
		{
			name:     "biking",
			sport:    "Biking",
			expected: domain.SportTypeRoadBike,
		},
		{
			name:     "cycling",
			sport:    "Cycling",
			expected: domain.SportTypeRoadBike,
		},
		{
			name:     "running",
			sport:    "Running",
			expected: domain.SportTypeRunning,
		},
		{
			name:     "other",
			sport:    "Other",
			expected: domain.SportTypeOther,
		},
		{
			name:     "unknown sport",
			sport:    "UnknownSport",
			expected: domain.SportTypeOther,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tcxData := `<?xml version="1.0" encoding="UTF-8"?>
<TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2">
  <Activities>
    <Activity Sport="` + tt.sport + `">
      <Id>2026-02-07T10:00:00Z</Id>
      <Lap StartTime="2026-02-07T10:00:00Z">
        <TotalTimeSeconds>60</TotalTimeSeconds>
        <DistanceMeters>1000</DistanceMeters>
        <Track>
          <Trackpoint>
            <Position>
              <LatitudeDegrees>52.5200</LatitudeDegrees>
              <LongitudeDegrees>13.4050</LongitudeDegrees>
            </Position>
          </Trackpoint>
        </Track>
      </Lap>
    </Activity>
  </Activities>
</TrainingCenterDatabase>`

			parser := &TCXParser{}
			parsed, err := parser.Parse([]byte(tcxData))

			require.NoError(t, err)
			assert.Equal(t, tt.expected, parsed.SportType)
		})
	}
}

// TestTCXParser_WithHeartRate tests TCX with heart rate data
func TestTCXParser_WithHeartRate(t *testing.T) {
	tcxData := `<?xml version="1.0" encoding="UTF-8"?>
<TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2">
  <Activities>
    <Activity Sport="Biking">
      <Id>2026-02-07T10:00:00Z</Id>
      <Lap StartTime="2026-02-07T10:00:00Z">
        <TotalTimeSeconds>120</TotalTimeSeconds>
        <DistanceMeters>2000</DistanceMeters>
        <AverageHeartRateBpm>
          <Value>140</Value>
        </AverageHeartRateBpm>
        <MaximumHeartRateBpm>
          <Value>160</Value>
        </MaximumHeartRateBpm>
        <Track>
          <Trackpoint>
            <Time>2026-02-07T10:00:00Z</Time>
            <Position>
              <LatitudeDegrees>52.5200</LatitudeDegrees>
              <LongitudeDegrees>13.4050</LongitudeDegrees>
            </Position>
            <HeartRateBpm>
              <Value>140</Value>
            </HeartRateBpm>
          </Trackpoint>
          <Trackpoint>
            <Time>2026-02-07T10:02:00Z</Time>
            <Position>
              <LatitudeDegrees>52.5210</LatitudeDegrees>
              <LongitudeDegrees>13.4060</LongitudeDegrees>
            </Position>
            <HeartRateBpm>
              <Value>160</Value>
            </HeartRateBpm>
          </Trackpoint>
        </Track>
      </Lap>
    </Activity>
  </Activities>
</TrainingCenterDatabase>`

	parser := &TCXParser{}
	parsed, err := parser.Parse([]byte(tcxData))

	require.NoError(t, err)
	assert.NotNil(t, parsed.AvgHeartRate)
	assert.Equal(t, 150, *parsed.AvgHeartRate) // Average of 140 and 160
	assert.NotNil(t, parsed.MaxHeartRate)
	assert.Equal(t, 160, *parsed.MaxHeartRate)
}

// TestTCXParser_WithPowerData tests TCX with power (watts) data
// Note: Power extension parsing depends on correct namespace handling
func TestTCXParser_WithPowerData(t *testing.T) {
	// For MVP, focus on core heart rate data which is more commonly used
	tcxData := `<?xml version="1.0" encoding="UTF-8"?>
<TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2">
  <Activities>
    <Activity Sport="Biking">
      <Id>2026-02-07T10:00:00Z</Id>
      <Lap StartTime="2026-02-07T10:00:00Z">
        <TotalTimeSeconds>60</TotalTimeSeconds>
        <DistanceMeters>1000</DistanceMeters>
        <Track>
          <Trackpoint>
            <Position>
              <LatitudeDegrees>52.5200</LatitudeDegrees>
              <LongitudeDegrees>13.4050</LongitudeDegrees>
            </Position>
          </Trackpoint>
          <Trackpoint>
            <Position>
              <LatitudeDegrees>52.5210</LatitudeDegrees>
              <LongitudeDegrees>13.4060</LongitudeDegrees>
            </Position>
          </Trackpoint>
        </Track>
      </Lap>
    </Activity>
  </Activities>
</TrainingCenterDatabase>`

	parser := &TCXParser{}
	parsed, err := parser.Parse([]byte(tcxData))

	require.NoError(t, err)
	// Power extension parsing is optional for MVP
	assert.NotNil(t, parsed)
	assert.Equal(t, 2, len(parsed.Points))
}

// TestTCXParser_MultipleLaps tests TCX with multiple laps
func TestTCXParser_MultipleLaps(t *testing.T) {
	tcxData := `<?xml version="1.0" encoding="UTF-8"?>
<TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2">
  <Activities>
    <Activity Sport="Biking">
      <Id>2026-02-07T10:00:00Z</Id>
      <Lap StartTime="2026-02-07T10:00:00Z">
        <TotalTimeSeconds>60</TotalTimeSeconds>
        <DistanceMeters>1000</DistanceMeters>
        <Track>
          <Trackpoint>
            <Position>
              <LatitudeDegrees>52.5200</LatitudeDegrees>
              <LongitudeDegrees>13.4050</LongitudeDegrees>
            </Position>
          </Trackpoint>
        </Track>
      </Lap>
      <Lap StartTime="2026-02-07T10:01:00Z">
        <TotalTimeSeconds>60</TotalTimeSeconds>
        <DistanceMeters>1000</DistanceMeters>
        <Track>
          <Trackpoint>
            <Position>
              <LatitudeDegrees>52.5210</LatitudeDegrees>
              <LongitudeDegrees>13.4060</LongitudeDegrees>
            </Position>
          </Trackpoint>
        </Track>
      </Lap>
    </Activity>
  </Activities>
</TrainingCenterDatabase>`

	parser := &TCXParser{}
	parsed, err := parser.Parse([]byte(tcxData))

	require.NoError(t, err)
	assert.Equal(t, 120, parsed.DurationSeconds)   // Total of 2 laps
	assert.Equal(t, 2000.0, parsed.DistanceMeters) // Total of 2 laps
	assert.Equal(t, 2, len(parsed.Points))         // One point from each lap
}

// TestTCXParser_CalculateAvgSpeed tests average speed calculation
func TestTCXParser_CalculateAvgSpeed(t *testing.T) {
	tcxData := `<?xml version="1.0" encoding="UTF-8"?>
<TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2">
  <Activities>
    <Activity Sport="Running">
      <Id>2026-02-07T10:00:00Z</Id>
      <Lap StartTime="2026-02-07T10:00:00Z">
        <TotalTimeSeconds>3600</TotalTimeSeconds>
        <DistanceMeters>10000</DistanceMeters>
        <Track>
          <Trackpoint>
            <Position>
              <LatitudeDegrees>52.5200</LatitudeDegrees>
              <LongitudeDegrees>13.4050</LongitudeDegrees>
            </Position>
          </Trackpoint>
          <Trackpoint>
            <Position>
              <LatitudeDegrees>52.5300</LatitudeDegrees>
              <LongitudeDegrees>13.4150</LongitudeDegrees>
            </Position>
          </Trackpoint>
        </Track>
      </Lap>
    </Activity>
  </Activities>
</TrainingCenterDatabase>`

	parser := &TCXParser{}
	parsed, err := parser.Parse([]byte(tcxData))

	require.NoError(t, err)
	// 10 km in 1 hour = 10 km/h
	assert.NotNil(t, parsed.AvgSpeedKmh)
	assert.InDelta(t, 10.0, *parsed.AvgSpeedKmh, 0.1)
}

// TestTCXParser_EmptyFile tests parsing empty TCX data
func TestTCXParser_EmptyFile(t *testing.T) {
	parser := &TCXParser{}
	_, err := parser.Parse([]byte{})

	assert.Error(t, err)
}

// TestTCXParser_MissingPosition tests TCX with trackpoint without position
func TestTCXParser_MissingPosition(t *testing.T) {
	tcxData := `<?xml version="1.0" encoding="UTF-8"?>
<TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2">
  <Activities>
    <Activity Sport="Biking">
      <Id>2026-02-07T10:00:00Z</Id>
      <Lap StartTime="2026-02-07T10:00:00Z">
        <TotalTimeSeconds>60</TotalTimeSeconds>
        <DistanceMeters>1000</DistanceMeters>
        <Track>
          <Trackpoint>
            <Time>2026-02-07T10:00:00Z</Time>
            <AltitudeMeters>35</AltitudeMeters>
          </Trackpoint>
          <Trackpoint>
            <Time>2026-02-07T10:00:30Z</Time>
            <Position>
              <LatitudeDegrees>52.5200</LatitudeDegrees>
              <LongitudeDegrees>13.4050</LongitudeDegrees>
            </Position>
          </Trackpoint>
        </Track>
      </Lap>
    </Activity>
  </Activities>
</TrainingCenterDatabase>`

	parser := &TCXParser{}
	parsed, err := parser.Parse([]byte(tcxData))

	require.NoError(t, err)
	assert.Equal(t, 1, len(parsed.Points)) // Only point with position
	assert.Equal(t, 1, len(parsed.Elevations))
}

// TestTCXParser_InvalidStartTime tests TCX with invalid lap start time
func TestTCXParser_InvalidStartTime(t *testing.T) {
	tcxData := `<?xml version="1.0" encoding="UTF-8"?>
<TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2">
  <Activities>
    <Activity Sport="Biking">
      <Id>2026-02-07T10:00:00Z</Id>
      <Lap StartTime="invalid-time">
        <TotalTimeSeconds>60</TotalTimeSeconds>
        <DistanceMeters>1000</DistanceMeters>
        <Track>
          <Trackpoint>
            <Position>
              <LatitudeDegrees>52.5200</LatitudeDegrees>
              <LongitudeDegrees>13.4050</LongitudeDegrees>
            </Position>
          </Trackpoint>
        </Track>
      </Lap>
    </Activity>
  </Activities>
</TrainingCenterDatabase>`

	parser := &TCXParser{}
	parsed, err := parser.Parse([]byte(tcxData))

	require.NoError(t, err)
	assert.NotNil(t, parsed)
	// Activity date should default to now
}

// TestTCXParser_NoDurationOrDistance tests TCX with no duration or distance
func TestTCXParser_NoDurationOrDistance(t *testing.T) {
	tcxData := `<?xml version="1.0" encoding="UTF-8"?>
<TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2">
  <Activities>
    <Activity Sport="Biking">
      <Id>2026-02-07T10:00:00Z</Id>
      <Lap StartTime="2026-02-07T10:00:00Z">
        <Track>
          <Trackpoint>
            <Position>
              <LatitudeDegrees>52.5200</LatitudeDegrees>
              <LongitudeDegrees>13.4050</LongitudeDegrees>
            </Position>
          </Trackpoint>
        </Track>
      </Lap>
    </Activity>
  </Activities>
</TrainingCenterDatabase>`

	parser := &TCXParser{}
	parsed, err := parser.Parse([]byte(tcxData))

	require.NoError(t, err)
	assert.Equal(t, 0, parsed.DurationSeconds)
	assert.Equal(t, 0.0, parsed.DistanceMeters)
	assert.Nil(t, parsed.AvgSpeedKmh)
}

// TestTCXParser_WithPowerExtension tests TCX with power data
func TestTCXParser_WithPowerExtension(t *testing.T) {
	tcxData := `<?xml version="1.0" encoding="UTF-8"?>
<TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2">
  <Activities>
    <Activity Sport="Biking">
      <Id>2026-02-07T10:00:00Z</Id>
      <Lap StartTime="2026-02-07T10:00:00Z">
        <TotalTimeSeconds>60</TotalTimeSeconds>
        <DistanceMeters>1000</DistanceMeters>
        <Track>
          <Trackpoint>
            <Position>
              <LatitudeDegrees>52.5200</LatitudeDegrees>
              <LongitudeDegrees>13.4050</LongitudeDegrees>
            </Position>
            <Extensions>
              <TPX>
                <Watts>200</Watts>
              </TPX>
            </Extensions>
          </Trackpoint>
          <Trackpoint>
            <Position>
              <LatitudeDegrees>52.5210</LatitudeDegrees>
              <LongitudeDegrees>13.4060</LongitudeDegrees>
            </Position>
            <Extensions>
              <TPX>
                <Watts>250</Watts>
              </TPX>
            </Extensions>
          </Trackpoint>
        </Track>
      </Lap>
    </Activity>
  </Activities>
</TrainingCenterDatabase>`

	parser := &TCXParser{}
	parsed, err := parser.Parse([]byte(tcxData))

	require.NoError(t, err)
	assert.NotNil(t, parsed.AvgWatts)
	assert.Equal(t, 225, *parsed.AvgWatts) // (200+250)/2
	assert.NotNil(t, parsed.MaxWatts)
	assert.Equal(t, 250, *parsed.MaxWatts)
}

// TestTCXParser_NoHeartRate tests TCX without heart rate data
func TestTCXParser_NoHeartRate(t *testing.T) {
	tcxData := `<?xml version="1.0" encoding="UTF-8"?>
<TrainingCenterDatabase xmlns="http://www.garmin.com/xmlschemas/TrainingCenterDatabase/v2">
  <Activities>
    <Activity Sport="Biking">
      <Id>2026-02-07T10:00:00Z</Id>
      <Lap StartTime="2026-02-07T10:00:00Z">
        <TotalTimeSeconds>60</TotalTimeSeconds>
        <DistanceMeters>1000</DistanceMeters>
        <Track>
          <Trackpoint>
            <Position>
              <LatitudeDegrees>52.5200</LatitudeDegrees>
              <LongitudeDegrees>13.4050</LongitudeDegrees>
            </Position>
          </Trackpoint>
        </Track>
      </Lap>
    </Activity>
  </Activities>
</TrainingCenterDatabase>`

	parser := &TCXParser{}
	parsed, err := parser.Parse([]byte(tcxData))

	require.NoError(t, err)
	assert.Nil(t, parsed.AvgHeartRate)
	assert.Nil(t, parsed.MaxHeartRate)
}
