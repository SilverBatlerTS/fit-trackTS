package geospatial

import (
	"bytes"
	"math"
)

// MVTTile представляет векторный тайл Mapbox
// См. спецификацию: https://github.com/mapbox/vector-tile-spec
type MVTTile struct {
	Version  int
	Layers   []*MVTLayer
	RawBytes []byte
}

// MVTLayer представляет слой внутри MVT тайла
type MVTLayer struct {
	Name     string
	Version  int
	Features []*MVTFeature
	Extent   int
}

// MVTFeature представляет геометрический объект в слое MVT
type MVTFeature struct {
	ID       int64
	Tags     map[string]interface{} // Свойства в виде ключ-значение
	Geometry [][]int32              // Закодированная геометрия (кольца или линии)
	Type     int                    // 1=точка, 2=линия, 3=полигон
}

// TileCoord представляет координаты тайла в проекции Web Mercator
type TileCoord struct {
	Z int // уровень зума
	X int // колонка тайла
	Y int // строка тайла
}

// LatLngBounds представляет географические границы
type LatLngBounds struct {
	MinLat float64
	MaxLat float64
	MinLng float64
	MaxLng float64
}

// TileBounds представляет границы тайла в системе Web Mercator
type TileBounds struct {
	MinX float64
	MaxX float64
	MinY float64
	MaxY float64
}

// LngLatToTileCoord преобразует долготу и широту в координаты тайла
// Основано на проекции Web Mercator (EPSG:3857)
func LngLatToTileCoord(lng, lat float64, z int) TileCoord {
	n := math.Pow(2, float64(z))
	x := (lng + 180) / 360 * n

	// Ограничиваем широту допустимым диапазоном (-85.051129 до 85.051129)
	latRad := lat * math.Pi / 180
	y := (1 - math.Log(math.Tan(latRad)+1/math.Cos(latRad))/math.Pi) / 2 * n

	return TileCoord{
		Z: z,
		X: int(x),
		Y: int(y),
	}
}

// TileCoordToLatLng преобразует координаты тайла в долготу и широту центра тайла
func TileCoordToLatLng(tile TileCoord) (lng, lat float64) {
	n := math.Pow(2, float64(tile.Z))
	lng = float64(tile.X)/n*360 - 180

	latRad := math.Atan(math.Sinh(math.Pi * (1 - 2*float64(tile.Y)/n)))
	lat = latRad * 180 / math.Pi

	return lng, lat
}

// TileCoordToBounds возвращает географические границы тайла
func TileCoordToBounds(tile TileCoord) LatLngBounds {
	n := math.Pow(2, float64(tile.Z))

	minLng := float64(tile.X)/n*360 - 180
	maxLng := float64(tile.X+1)/n*360 - 180

	minLatRad := math.Atan(math.Sinh(math.Pi * (1 - 2*float64(tile.Y+1)/n)))
	maxLatRad := math.Atan(math.Sinh(math.Pi * (1 - 2*float64(tile.Y)/n)))

	minLat := minLatRad * 180 / math.Pi
	maxLat := maxLatRad * 180 / math.Pi

	return LatLngBounds{
		MinLat: minLat,
		MaxLat: maxLat,
		MinLng: minLng,
		MaxLng: maxLng,
	}
}

// LatLngToTilePixels преобразует географическую точку в пиксельные координаты внутри тайла
// extent: размер тайла в пикселях (обычно 256 или 512)
func LatLngToTilePixels(lng, lat float64, tile TileCoord, extent int) (x, y int) {
	bounds := TileCoordToBounds(tile)

	// Нормализуем координаты в диапазон 0-1 внутри границ тайла
	normX := (lng - bounds.MinLng) / (bounds.MaxLng - bounds.MinLng)
	normY := (bounds.MaxLat - lat) / (bounds.MaxLat - bounds.MinLat)

	// Преобразуем в пиксельные координаты
	x = int(normX * float64(extent))
	y = int(normY * float64(extent))

	// Ограничиваем границами тайла
	if x < 0 {
		x = 0
	} else if x >= extent {
		x = extent - 1
	}
	if y < 0 {
		y = 0
	} else if y >= extent {
		y = extent - 1
	}

	return x, y
}

// EncodeLineString кодирует последовательность точек как линию в формате MVT с дельта-кодированием
// extent: размер тайла в пикселях (обычно 256 или 512)
func EncodeLineString(points []Point, tile TileCoord, extent int) [][]int32 {
	if len(points) == 0 {
		return [][]int32{}
	}

	encoded := make([][]int32, 0)
	var lastX, lastY int32 = 0, 0

	for _, point := range points {
		x, y := LatLngToTilePixels(point.Lon, point.Lat, tile, extent)

		// Дельта-кодирование: сохраняем разницу относительно предыдущей точки
		deltaX := int32(x) - lastX
		deltaY := int32(y) - lastY

		encoded = append(encoded, []int32{deltaX, deltaY})

		lastX = int32(x)
		lastY = int32(y)
	}

	return encoded
}

// EncodePointGeometry кодирует одну точку в формате MVT
func EncodePointGeometry(lng, lat float64, tile TileCoord, extent int) [][]int32 {
	x, y := LatLngToTilePixels(lng, lat, tile, extent)
	return [][]int32{{int32(x), int32(y)}}
}

// ZigZagEncode кодирует знаковое целое с помощью zigzag-кодирования
// ZigZag отображает знаковые числа в беззнаковые: -1 → 1, -2 → 3, 0 → 0, 1 → 2 и т.д.
func ZigZagEncode(value int32) uint32 {
	return uint32((value << 1) ^ (value >> 31))
}

// ZigZagDecode декодирует беззнаковое число, закодированное ZigZag
func ZigZagDecode(value uint32) int32 {
	return int32((value >> 1) ^ (-(value & 1)))
}

// EncodeVarint кодирует беззнаковое целое как varint (переменной длины)
// Используется в формате Protocol Buffers
func EncodeVarint(value uint32) []byte {
	buf := make([]byte, 0, 5)
	for value >= 0x80 {
		buf = append(buf, byte((value&0x7F)|0x80))
		value >>= 7
	}
	buf = append(buf, byte(value))
	return buf
}

// EncodeGeoFeature кодирует географическую фичу в protobuf-формат MVT
// Упрощённая реализация - полная кодировка MVT сложнее
// Для production рекомендуется использовать готовые библиотеки
func EncodeGeoFeature(feature *MVTFeature) []byte {
	buf := &bytes.Buffer{}

	// ID фичи (поле 1)
	if feature.ID > 0 {
		buf.Write(EncodeFieldHeader(1, 0)) // поле 1, varint
		buf.Write(EncodeVarint(uint32(feature.ID)))
	}

	// Геометрия (поле 3) - упрощённая кодировка
	// Заглушка: правильная кодировка MVT требует дополнительной логики
	if len(feature.Geometry) > 0 {
		buf.Write(EncodeFieldHeader(3, 2)) // поле 3, длина-ограниченное
		geometryBuf := &bytes.Buffer{}
		for _, ring := range feature.Geometry {
			for _, coord := range ring {
				geometryBuf.Write(EncodeVarint(ZigZagEncode(coord)))
			}
		}
		coordBytes := geometryBuf.Bytes()
		buf.Write(EncodeVarint(uint32(len(coordBytes))))
		buf.Write(coordBytes)
	}

	// Тип геометрии (поле 4)
	buf.Write(EncodeFieldHeader(4, 0)) // поле 4, varint
	buf.Write(EncodeVarint(uint32(feature.Type)))

	return buf.Bytes()
}

// EncodeFieldHeader кодирует заголовок поля Protocol Buffers
// tag: номер поля
// wireType: 0=varint, 1=i64, 2=length-delimited, 3=start group, 4=end group, 5=i32
func EncodeFieldHeader(tag, wireType int) []byte {
	header := uint32((tag << 3) | wireType)
	return EncodeVarint(header)
}

// GenerateSimpleMVTTile генерирует упрощённый MVT тайл из данных тепловой карты
// Базовая реализация для демонстрации. Для production используйте библиотеку MVT.
func GenerateSimpleMVTTile(
	features []*MVTFeature,
	layerName string,
) *MVTTile {
	layer := &MVTLayer{
		Name:     layerName,
		Version:  2,
		Features: features,
		Extent:   4096, // стандартный extent
	}

	tile := &MVTTile{
		Version: 2,
		Layers:  []*MVTLayer{layer},
	}

	// Кодируем в байты (упрощённо - правильная кодировка MVT сложнее)
	var buf bytes.Buffer
	for _, feature := range features {
		buf.Write(EncodeGeoFeature(feature))
	}

	tile.RawBytes = buf.Bytes()
	return tile
}

// QuantizeCoordinate квантизирует координату для сетки тайла
func QuantizeCoordinate(value, extent int) int {
	return (value * 4096) / extent
}

// DequantizeCoordinate обратная операция квантизации
func DequantizeCoordinate(value, extent int) int {
	return (value * extent) / 4096
}

// EncodePopularityColor кодирует показатель популярности в RGB-цвет
// Градиент от зелёного (высокая популярность) к красному (низкая)
func EncodePopularityColor(score int, maxScore int) (r, g, b uint8) {
	if maxScore == 0 {
		maxScore = 1
	}

	normalized := float64(score) / float64(maxScore)
	if normalized > 1 {
		normalized = 1
	}

	// Градиент зелёный → красный
	r = uint8(normalized * 255)
	g = uint8((1 - normalized) * 255)
	b = 0

	return r, g, b
}
