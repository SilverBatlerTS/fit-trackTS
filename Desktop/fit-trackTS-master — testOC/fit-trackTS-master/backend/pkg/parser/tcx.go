package parser

import (
	"encoding/xml"
	"fmt"
	"time"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/pkg/geospatial"
)

// TCXParser парсит TCX файлы
type TCXParser struct{}

// Структуры TCX для XML-парсинга
type TCX struct {
	XMLName    xml.Name   `xml:"TrainingCenterDatabase"`
	Activities []Activity `xml:"Activities>Activity"`
}

type Activity struct {
	Sport string `xml:"Sport,attr"`
	Id    string `xml:"Id"`
	Lap   []Lap  `xml:"Lap"`
}

type Lap struct {
	StartTime        string     `xml:"StartTime,attr"`
	TotalTimeSeconds *float64   `xml:"TotalTimeSeconds"`
	DistanceMeters   *float64   `xml:"DistanceMeters"`
	AverageHeartRate *HeartRate `xml:"AverageHeartRateBpm>Value"`
	MaximumHeartRate *HeartRate `xml:"MaximumHeartRateBpm>Value"`
	Track            Track      `xml:"Track"`
}

type HeartRate struct {
	Value int `xml:",chardata"`
}

type Track struct {
	TrackPoint []TrackPoint `xml:"Trackpoint"`
}

type TrackPoint struct {
	Time           *string        `xml:"Time"`
	Position       *Position      `xml:"Position"`
	AltitudeMeters *float64       `xml:"AltitudeMeters"`
	HeartRateBpm   *HeartRate     `xml:"HeartRateBpm>Value"`
	Extensions     *TCXExtensions `xml:"Extensions>TPX"`
}

type Position struct {
	LatitudeDegrees  float64 `xml:"LatitudeDegrees"`
	LongitudeDegrees float64 `xml:"LongitudeDegrees"`
}

type TCXExtensions struct {
	Speed *float64 `xml:"Speed"`
	Watts *int     `xml:"Watts"`
}

// Parse парсит TCX-файл и извлекает данные активности
func (p *TCXParser) Parse(fileData []byte) (*ParsedActivity, error) {
	var tcx TCX
	if err := xml.Unmarshal(fileData, &tcx); err != nil {
		return nil, fmt.Errorf("failed to unmarshal TCX: %w", err)
	}

	if len(tcx.Activities) == 0 {
		return nil, fmt.Errorf("no activities found in TCX file")
	}

	activity := tcx.Activities[0]
	parsed := &ParsedActivity{
		SportType:    domain.SportTypeOther,
		ActivityDate: time.Now(),
		Points:       []geospatial.Point{},
		Elevations:   []float64{},
	}

	// Определить тип спорта
	switch activity.Sport {
	case "Biking", "Cycling":
		parsed.SportType = domain.SportTypeRoadBike
	case "Running":
		parsed.SportType = domain.SportTypeRunning
	case "Other":
		parsed.SportType = domain.SportTypeOther
	default:
		parsed.SportType = domain.SportTypeOther
	}

	var totalDistance float64
	var totalDuration int
	var heartRates []int
	var powers []int
	var startTime *time.Time

	// Обработать все laps
	for _, lap := range activity.Lap {
		// Распарсить время начала
		if startTime == nil {
			t, err := time.Parse(time.RFC3339, lap.StartTime)
			if err != nil {
				t, err = time.Parse("2006-01-02T15:04:05Z", lap.StartTime)
			}
			if err == nil {
				startTime = &t
				parsed.ActivityDate = t
			}
		}

		if lap.TotalTimeSeconds != nil {
			totalDuration += int(*lap.TotalTimeSeconds)
		}

		if lap.DistanceMeters != nil {
			totalDistance += *lap.DistanceMeters
		}

		// Обработать точки трека
		for _, pt := range lap.Track.TrackPoint {
			if pt.Position != nil {
				point := geospatial.Point{
					Lat: pt.Position.LatitudeDegrees,
					Lon: pt.Position.LongitudeDegrees,
				}
				parsed.Points = append(parsed.Points, point)
			}

			if pt.AltitudeMeters != nil {
				parsed.Elevations = append(parsed.Elevations, *pt.AltitudeMeters)
			}

			if pt.HeartRateBpm != nil {
				heartRates = append(heartRates, pt.HeartRateBpm.Value)
			}

			if pt.Extensions != nil && pt.Extensions.Watts != nil {
				powers = append(powers, *pt.Extensions.Watts)
			}
		}
	}

	parsed.DistanceMeters = totalDistance
	parsed.DurationSeconds = totalDuration

	// Вычислить средний и максимальный пульс
	if len(heartRates) > 0 {
		sum := 0
		max := 0
		for _, hr := range heartRates {
			sum += hr
			if hr > max {
				max = hr
			}
		}
		avgHR := sum / len(heartRates)
		parsed.AvgHeartRate = &avgHR
		parsed.MaxHeartRate = &max
	}

	// Вычислить среднюю и максимальную мощность (Watts)
	if len(powers) > 0 {
		sum := 0
		max := 0
		for _, p := range powers {
			sum += p
			if p > max {
				max = p
			}
		}
		avgWatts := sum / len(powers)
		parsed.AvgWatts = &avgWatts
		parsed.MaxWatts = &max
	}

	// Вычислить среднюю скорость (km/h)
	if parsed.DurationSeconds > 0 && parsed.DistanceMeters > 0 {
		avgSpeed := (parsed.DistanceMeters / 1000.0) / (float64(parsed.DurationSeconds) / 3600.0)
		parsed.AvgSpeedKmh = &avgSpeed
	}

	return parsed, nil
}
