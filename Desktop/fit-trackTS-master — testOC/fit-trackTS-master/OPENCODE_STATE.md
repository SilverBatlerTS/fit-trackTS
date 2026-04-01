# OPENCODE_STATE.md

## Карта сервисов и связей

```
Frontend (React + TypeScript)
    ↓ REST API
Backend (Go 1.22 + Gin)
    ↓
Handler → Service → Repository → Domain
    ↓
PostgreSQL 16 + PostGIS 3.4 + pgRouting 4.0.x
    ↓
Redis (кэширование MVT-тайлов, rate-limiting)
```

### Цепочка Parser → Map-matching → popularity_score:

1. **Parser** (`pkg/parser/`): Парсит файлы FIT/GPX/TCX → `ParsedActivity` с точками, высотой, метриками.
2. **ActivityService** (`internal/service/activity_service.go`): Загружает файл, парсит, конвертирует в `Activity`, сохраняет геометрию через `ST_MakeLine`.
3. **MapMatchingService** (`internal/service/mapmatching_service.go`): После сохранения активности запускает map matching:
   - Берет точки из `ParsedActivity.Points`
   - Ищет ближайшие ребра через `routingRepo.GetEdgesNear` (PostGIS `ST_DWithin`)
   - Привязывает точки к ребрам (алгоритм перпендикулярной проекции в `pkg/geospatial/mapmatching.go`)
   - Обновляет `popularity_score` через `IncrementPopularityScoreBatch` (атомарно на уровне БД)
4. **RoutingRepository** (`internal/repository/routing_repository.go`): Реализует запросы к БД, включая обновление `popularity_score`.

## Подробное описание текущей цепочки Parser → Map-matching → popularity_score

### 1. Парсинг (Parser)
- **FIT**: `pkg/parser/fit.go` — использует `github.com/tormoder/fit`, конвертирует semicircles в градусы.
- **GPX**: `pkg/parser/gpx.go` — парсит XML, извлекает точки, высоту, пульс.
- **TCX**: `pkg/parser/tcx.go` — парсит XML, извлекает точки, дистанцию, пульс.
- **Общая логика**: `parser.go` — фабрика парсеров, `ConvertToActivity` вычисляет дистанцию, набор высоты, среднюю скорость.

### 2. Map Matching
- **Алгоритм**: `pkg/geospatial/mapmatching.go` — перпендикулярная проекция (без HMM).
- **Сервис**: `internal/service/mapmatching_service.go` — оркестрирует процесс:
  - `MatchActivityGeometry`: обрабатывает все точки, группирует в сегменты.
  - `matchSinglePoint`: **ЗАГЛУШКА** — не реализован поиск ближайшего ребра и проекция.
  - `UpdateEdgePopularityFromMatching`: вызывает `IncrementPopularityScoreBatch`.

### 3. Popularity Score
- **Обновление**: `IncrementPopularityScoreBatch` в репозитории — атомарный UPDATE.
- **Использование**: Heatmap, MVT-тайлы, hot edges.

## Текущий техдолг

1. **Map matching не работает**: `matchSinglePoint` — заглушка, не реализован поиск ближайшего ребра и проекция.
2. **Низкое покрытие service**: 37.2%, нужно дополнить тесты.
3. **MVT-кодирование упрощено**: `EncodeGeoFeature` — заглушка, не полная спецификация MVT.
4. **Нет интеграционных тестов без Docker**: Тесты с testcontainers требуют Docker.

## Глобальный план (Топ-5 приоритетных модулей)

1. **internal/service/mapmatching_service.go** — нужно реализовать `matchSinglePoint`.
2. **internal/service/activity_service.go** — покрытие 37.2%, нужно дополнить тесты.
3. **internal/repository/routing_repository.go** — проверить реализацию `IncrementPopularityScoreBatch`.
4. **pkg/jwt** — покрытие 0%, нужно написать тесты.
5. **internal/handler** — проверить тесты (E2E, интеграционные).

## Статус

- **Git LF**: Настроен (`core.autocrlf false`, `core.eol lf`).
- **Текущая ветка**: `refactor/parser`.
- **Покрытие**: parser 61.7%, service 37.2%, geospatial 61.3%, jwt 0%.
- **Docker**: Не требуется для unit-тестов.
- **Последний коммит**: `[parser] Add edge case tests and fix nil ParsedActivity handling`

## Выполненная работа

### 2026-04-01: Тесты для pkg/geospatial
- Добавлены тесты для `mapmatching.go` (12 тестов)
- Добавлены тесты для `mvt.go` (15 тестов)
- Добавлены тесты для `geometry.go` (3 теста)
- Покрытие `pkg/geospatial` увеличено с 0% до 61.3%
- Все тесты проходят

### 2026-04-01: Тесты для pkg/parser
- Добавлены edge case тесты для GPX (invalid coordinates, elevation, time, empty file, multiple tracks)
- Добавлены edge case тесты для TCX (empty file, missing position, invalid start time, power extensions)
- Добавлены тесты для ConvertToActivity (nil ParsedActivity, invalid user ID, elevation calculation)
- Исправлен баг: `ConvertToActivity` теперь проверяет `parsed` на nil
- Покрытие `pkg/parser` увеличено с 54.1% до 61.7%
- Все тесты проходят
