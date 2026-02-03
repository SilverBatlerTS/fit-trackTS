package parser

import (
	"bytes"
	"fmt"
	"time"

	fit "github.com/tormoder/fit"

	"github.com/fittrack/api/internal/domain"
	"github.com/fittrack/api/pkg/geospatial"
)

// FITParser парсит FIT файлы с использованием библиотеки tormoder/fit
type FITParser struct{}

// semicirclesToDeg конвертирует значения в полукругах FIT в градусы
func semicirclesToDeg(v int32) float64 {
	// FIT semicircles: value * (180 / 2^31)
	return float64(v) * (180.0 / float64(1<<31))
}

// Parse парсит FIT-файл и извлекает данные активности
func (p *FITParser) Parse(fileData []byte) (*ParsedActivity, error) {
	if len(fileData) == 0 {
		return nil, fmt.Errorf("пустой FIT-файл")
	}

	// Декодировать FIT-файл
	f, err := fit.Decode(bytes.NewReader(fileData))
	if err != nil {
		return nil, fmt.Errorf("не удалось декодировать FIT: %w", err)
	}

	parsed := &ParsedActivity{
		SportType:    domain.SportTypeOther,
		ActivityDate: time.Now(),
		Points:       []geospatial.Point{},
		Elevations:   []float64{},
	}

	var startTime *time.Time
	var endTime *time.Time
	var heartRates []int
	var powers []int

	// Файл активности (records, sessions)
	if activityFile, err := f.Activity(); err == nil && activityFile != nil {
		// Записи (records)
		for _, r := range activityFile.Records {
			if r == nil {
				continue
			}
			// Координаты
			if !r.PositionLat.Invalid() && !r.PositionLong.Invalid() {
				lat := r.PositionLat.Degrees()
				lon := r.PositionLong.Degrees()
				parsed.Points = append(parsed.Points, geospatial.Point{Lon: lon, Lat: lat})
			}

			// Высота (altitude)
			if r.Altitude != 0 {
				parsed.Elevations = append(parsed.Elevations, float64(r.Altitude))
			}

			// Пульс и мощность
			if r.HeartRate != 0 {
				heartRates = append(heartRates, int(r.HeartRate))
			}
			if r.Power != 0 {
				powers = append(powers, int(r.Power))
			}

			// Временная метка
			if !r.Timestamp.IsZero() {
				t := r.Timestamp
				if startTime == nil {
					st := t
					startTime = &st
				}
				endTime = &t
			}
		}

		// Сессии - берем первую сессию для сводной информации
		if len(activityFile.Sessions) > 0 {
			s := activityFile.Sessions[0]
			if !s.StartTime.IsZero() {
				parsed.ActivityDate = s.StartTime
			}
			if s.TotalElapsedTime != 0 {
				parsed.DurationSeconds = int(s.TotalElapsedTime)
			}
			if s.TotalDistance != 0 {
				parsed.DistanceMeters = float64(s.TotalDistance)
			}
			// Map sport
			switch s.Sport {
			case fit.SportRunning:
				parsed.SportType = domain.SportTypeRunning
			case fit.SportCycling:
				// If subsport indicates mountain, map to MTB
				// Если подсорт указывает на mountain, считаем MTB
				if len(activityFile.Sessions) > 0 && activityFile.Sessions[0].SubSport == fit.SubSportMountain {
					parsed.SportType = domain.SportTypeMTB
				} else {
					parsed.SportType = domain.SportTypeRoadBike
				}
			default:
				parsed.SportType = domain.SportTypeOther
			}
		}
	}

	// Вычислить длительность, если не указана
	if parsed.DurationSeconds == 0 && startTime != nil && endTime != nil {
		parsed.DurationSeconds = int(endTime.Sub(*startTime).Seconds())
	}

	// Агрегировать пульс и мощность
	if len(heartRates) > 0 {
		var sum int
		max := heartRates[0]
		for _, v := range heartRates {
			sum += v
			if v > max {
				max = v
			}
		}
		avg := sum / len(heartRates)
		parsed.AvgHeartRate = &avg
		parsed.MaxHeartRate = &max
	}

	if len(powers) > 0 {
		var sum int
		max := powers[0]
		for _, v := range powers {
			sum += v
			if v > max {
				max = v
			}
		}
		avg := sum / len(powers)
		parsed.AvgWatts = &avg
		parsed.MaxWatts = &max
	}

	// Вычислить дистанцию, если не указана
	if parsed.DistanceMeters == 0 && len(parsed.Points) > 1 {
		parsed.DistanceMeters = geospatial.CalculateDistance(parsed.Points)
	}

	return parsed, nil
}
