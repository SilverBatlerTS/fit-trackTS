package parser

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"time"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/pkg/geospatial"
)

// GPXParser парсит GPX файлы
type GPXParser struct{}

// Структуры GPX для XML-парсинга
type GPX struct {
	XMLName xml.Name `xml:"gpx"`
	Version string   `xml:"version,attr"`
	Trk     []Trk    `xml:"trk"`
}

type Trk struct {
	Name   string   `xml:"name"`
	TrkSeg []TrkSeg `xml:"trkseg"`
}

type TrkSeg struct {
	TrkPt []TrkPt `xml:"trkpt"`
}

type TrkPt struct {
	Lat        string      `xml:"lat,attr"`
	Lon        string      `xml:"lon,attr"`
	Ele        *string     `xml:"ele"`
	Time       *string     `xml:"time"`
	Extensions *Extensions `xml:"extensions"`
}

type Extensions struct {
	HeartRate *int `xml:"http://www.garmin.com/xmlschemas/TrackPointExtension/v1>TrackPointExtension>hr"`
	Power     *int `xml:"http://www.garmin.com/xmlschemas/PowerExtension/v1>Power>PowerInWatts"`
}

// Parse парсит GPX-файл и извлекает данные активности
func (p *GPXParser) Parse(fileData []byte) (*ParsedActivity, error) {
	var gpx GPX
	if err := xml.Unmarshal(fileData, &gpx); err != nil {
		return nil, fmt.Errorf("failed to unmarshal GPX: %w", err)
	}

	if len(gpx.Trk) == 0 {
		return nil, fmt.Errorf("no tracks found in GPX file")
	}

	parsed := &ParsedActivity{
		SportType:    domain.SportTypeOther,
		ActivityDate: time.Now(),
		Points:       []geospatial.Point{},
		Elevations:   []float64{},
	}

	// Обработать первый трек
	track := gpx.Trk[0]
	if track.Name != "" {
		// Could use track name to determine sport type
	}

	var startTime, endTime *time.Time
	var heartRates []int
	var powers []int

	// Обработать все сегменты трека
	for _, seg := range track.TrkSeg {
		for _, pt := range seg.TrkPt {
			// Разбор координат
			lat, err := strconv.ParseFloat(pt.Lat, 64)
			if err != nil {
				continue
			}
			lon, err := strconv.ParseFloat(pt.Lon, 64)
			if err != nil {
				continue
			}

			point := geospatial.Point{Lat: lat, Lon: lon}
			parsed.Points = append(parsed.Points, point)

			// Разбор высоты
			if pt.Ele != nil {
				ele, err := strconv.ParseFloat(*pt.Ele, 64)
				if err == nil {
					parsed.Elevations = append(parsed.Elevations, ele)
				}
			}

			// Разбор временной метки
			if pt.Time != nil {
				t, err := time.Parse(time.RFC3339, *pt.Time)
				if err != nil {
					// Try alternative format
					t, err = time.Parse("2006-01-02T15:04:05Z", *pt.Time)
				}
				if err == nil {
					if startTime == nil {
						startTime = &t
						parsed.ActivityDate = t
					}
					endTime = &t
				}
			}

			// Разбор расширений (пульс, мощность)
			if pt.Extensions != nil {
				if pt.Extensions.HeartRate != nil {
					heartRates = append(heartRates, *pt.Extensions.HeartRate)
				}
				if pt.Extensions.Power != nil {
					powers = append(powers, *pt.Extensions.Power)
				}
			}
		}
	}

	// Вычислить продолжительность
	if startTime != nil && endTime != nil {
		parsed.DurationSeconds = int(endTime.Sub(*startTime).Seconds())
	}

	// Вычислить средние значения пульса и мощности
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

	// Вычислить дистанцию по точкам
	if len(parsed.Points) > 1 {
		parsed.DistanceMeters = geospatial.CalculateDistance(parsed.Points)
	}

	// Вычислить скорость, если есть дистанция и длительность
	if parsed.DurationSeconds > 0 && parsed.DistanceMeters > 0 {
		avgSpeed := (parsed.DistanceMeters / 1000.0) / (float64(parsed.DurationSeconds) / 3600.0)
		parsed.AvgSpeedKmh = &avgSpeed
	}

	return parsed, nil
}
