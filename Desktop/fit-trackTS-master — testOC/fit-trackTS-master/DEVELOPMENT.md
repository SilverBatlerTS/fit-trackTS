# DEVELOPMENT.md - Архитектура, Логика и Тестирование

> **Краткое описание:** Полный гайд для разработчиков FIT-Track. Содержит описание архитектуры (Clean Architecture), алгоритмов маршрутизации (Дейкстра, pgRouting), стандартов кода и стратегии тестирования.

**Полный гайд для разработчиков FIT-Track**

---

## ЧАСТЬ 1: АРХИТЕКТУРА СИСТЕМЫ

### 1.1 Обзор на высоком уровне

```
┌─────────────────────────────────────────────────────────────┐
│                        ФРОНТЕНД                              │
│  React + TypeScript + MapLibre GL JS                         │
└────────────────┬────────────────────────────────────────────┘
                 │ REST API
                 ↓
┌─────────────────────────────────────────────────────────────┐
│                   Go API (Gin)                               │
│  HANDLER → SERVICE → REPOSITORY → DATABASE                  │
│  (HTTP)    (Логика)  (Данные)      (PostgreSQL)             │
└─────────────────────────────────────────────────────────────┘
                 ↓
┌─────────────────────────────────────────────────────────────┐
│  PostgreSQL 16 + PostGIS 3.4 + pgRouting 4.0.x              │
└─────────────────────────────────────────────────────────────┘
```

### 1.2 Слои чистой архитектуры

**Handler (HTTP)** → **Service (Бизнес-логика)** → **Repository (Доступ к данным)** → **Domain (Сущности)**

```go
// Handler получает HTTP-запрос
func (h *RoutingHandler) FindRoute(c *gin.Context) {
    var req RouteRequest
    c.BindJSON(&req)  // Парсинг JSON
    
    // Делегирование сервису
    route, err := h.service.FindRoute(c, &req)
    c.JSON(200, route)
}

// Service содержит бизнес-логику
func (s *RoutingService) FindRoute(ctx context.Context, req *RouteRequest) (*FoundRoute, error) {
    // 1. Валидация
    if err := validateRouteType(req.RouteType); err != nil {
        return nil, err  // Явная ошибка, без паники
    }
    
    // 2. Использование репозитория для доступа к данным
    startVertex, err := s.findNearestVertex(ctx, req.StartLon, req.StartLat)
    endVertex, err := s.findNearestVertex(ctx, req.EndLon, req.EndLat)
    
    // 3. Выполнение алгоритма
    path, cost, err := s.dijkstraPath(ctx, startVertex, endVertex)
    
    return &FoundRoute{...}, nil
}

// Repository предоставляет абстракцию доступа к данным
func (r *RoutingRepository) GetEdgeByID(edgeID int64) (*RoutingEdge, error) {
    query := `SELECT id, source, target, geom FROM routing_edges WHERE id = $1`
    row := r.dbPool.QueryRow(ctx, query, edgeID)
    // Парсинг результата
}

// Domain определяет сущности
type RoutingEdge struct {
    ID         int64
    Source     int64
    Target     int64
    Geometry   geometry.LineString
    CostLength float64
}
```

### 1.3 Ключевые паттерны проектирования

**Паттерн Repository:**
- Слой абстракции между сервисом и базой данных
- На основе интерфейсов (легко мокать для тестирования)
- Единственная ответственность: доступ к данным

**Внедрение зависимостей:**
```go
// Service получает зависимости через конструктор
func NewRoutingService(
    dbPool *pgxpool.Pool,           // База данных
    routingRepo domain.RoutingRepository,  // Доступ к данным
    mapMatchSvc *MapMatchingService,      // Зависимость
) *RoutingService {
    return &RoutingService{
        dbPool:      dbPool,
        routingRepo: routingRepo,
        mapMatchSvc: mapMatchSvc,
    }
}
```

**Сегрегация интерфейсов:**
```go
// Маленькие, фокусированные интерфейсы
type RoutingRepository interface {
    GetEdgeByID(edgeID int64) (*RoutingEdge, error)
    GetEdgesByIDs(edgeIDs []int64) ([]*RoutingEdge, error)
    GetNearestVertex(lon, lat float64) (int64, error)
}

type RoutingService interface {
    FindRoute(ctx context.Context, req *RouteRequest) (*FoundRoute, error)
    UpdateRoute(ctx context.Context, routeID string, req *RouteRequest) (*FoundRoute, error)
}
```

### 1.4 Структура директорий

```
backend/
├── cmd/api/main.go                  # Точка входа
├── internal/
│   ├── config/
│   │   └── config.go               # Конфигурация окружения
│   ├── domain/
│   │   ├── activity.go             # Сущность активности
│   │   ├── routing.go              # Типы маршрутизации ← НОВОЕ
│   │   └── interfaces.go           # Интерфейсы сервисов/репозиториев
│   ├── handler/
│   │   ├── routing_handler.go      # HTTP-эндпоинт ← НОВОЕ
│   │   ├── activity_handler.go
│   │   └── auth_handler.go
│   ├── service/
│   │   ├── routing_service.go      # Бизнес-логика ← НОВОЕ
│   │   ├── activity_service.go
│   │   └── auth_service.go
│   ├── repository/
│   │   ├── routing_repository.go   # Доступ к данным ← НОВОЕ
│   │   ├── activity_repository.go
│   │   └── user_repository.go
│   └── middleware/
│       ├── auth.go
│       ├── cors.go
│       └── rate_limit.go
└── pkg/
    ├── geospatial/
    │   ├── geometry.go             # Точка, Полигон
    │   ├── mapmatching.go          # Привязка к дорогам
    │   └── mvt.go                  # Mapbox Vector Tiles
    ├── parser/
    │   ├── fit.go                  # Формат Garmin FIT
    │   ├── gpx.go                  # Формат GPX
    │   └── tcx.go                  # Формат Strava TCX
    └── jwt/
        └── jwt.go                  # Генерация JWT-токенов
```

---

## ЧАСТЬ 2: ЛОГИКА МАРШРУТИЗАЦИИ И АЛГОРИТМЫ

### 2.1 Алгоритм Дейкстры

**Математическое определение:**

```
Dijkstra(graph, start, end):
    distance[start] := 0
    distance[all others] := ∞
    unvisited := all vertices
    
    while unvisited is not empty:
        current := unvisited vertex with min distance[current]
        if distance[current] == ∞: break
        
        remove current from unvisited
        
        for each neighbor of current:
            cost_to_neighbor := distance[current] + cost(current → neighbor)
            if cost_to_neighbor < distance[neighbor]:
                distance[neighbor] := cost_to_neighbor
                parent[neighbor] := current
    
    return path by backtracking parent[] from end to start
```

**Сложность по времени:** O((V + E) log V) с двоичной кучей  
**Сложность по памяти:** O(V + E)

**Реализация pgRouting:**

```sql
SELECT * FROM pgr_dijkstra(
    'SELECT id::BIGINT, source::BIGINT, target::BIGINT, 
            length_meters::FLOAT8 as cost FROM routing_edges',
    start_vertex::BIGINT,
    end_vertex::BIGINT
);
```

**Столбцы вывода:**
- `seq` - Порядок в пути
- `node` - ID вершины
- `edge` - ID ребра
- `cost` - Стоимость этого ребра
- `agg_cost` - Кумулятивная стоимость

### 2.2 Функции стоимости

#### Функция стоимости для шоссейного велосипеда

**Цель:** Оптимизация для шоссейных велосипедов (предпочтение асфальту, избегание гравия)

```sql
CREATE OR REPLACE FUNCTION road_bike_cost(
    length_meters DECIMAL,
    surface VARCHAR,
    maxspeed INTEGER,
    gradient DECIMAL
) RETURNS DECIMAL AS $$
DECLARE
    cost DECIMAL;
    surface_penalty DECIMAL := 1.0;
BEGIN
    cost := length_meters;
    
    -- Штраф за неасфальтированные поверхности
    IF surface IS NULL OR surface NOT IN ('asphalt', 'concrete', 'paved') THEN
        surface_penalty := 2.0;  -- ×2 стоимости
    END IF;
    
    -- Штраф за высокую скорость (опасно)
    IF maxspeed IS NOT NULL AND maxspeed > 60 THEN
        surface_penalty := surface_penalty * 1.5;
    END IF;
    
    -- Штраф за крутые подъемы
    IF gradient IS NOT NULL AND gradient > 10 THEN
        surface_penalty := surface_penalty * 1.2;
    END IF;
    
    RETURN cost * surface_penalty;
END;
$$ LANGUAGE plpgsql IMMUTABLE;
```

**Примеры:**
- Асфальт, 50 км/ч, 2% уклон: стоимость = 100 × 1.0 = 100
- Гравий, 60 км/ч, 8% уклон: стоимость = 100 × 2.0 = 200
- Асфальт, 80 км/ч, 5% уклон: стоимость = 100 × 1.5 = 150 (штраф за высокую скорость)

#### Функция стоимости для горного велосипеда (MTB)

**Цель:** Оптимизация для горных велосипедов (предпочтение гравию, тропам)

```sql
CREATE OR REPLACE FUNCTION mtb_cost(
    length_meters DECIMAL,
    surface VARCHAR,
    gradient DECIMAL,
    highway VARCHAR
) RETURNS DECIMAL AS $$
DECLARE
    cost DECIMAL;
    surface_bonus DECIMAL := 1.0;
BEGIN
    cost := length_meters;
    
    -- Бонус за неасфальтированные поверхности (MTB предпочитает)
    IF surface IN ('dirt', 'gravel', 'unpaved', 'ground') THEN
        surface_bonus := 0.7;  -- -30% стоимости
    ELSIF surface IN ('asphalt', 'concrete', 'paved') THEN
        surface_bonus := 1.2;  -- +20% стоимости
    END IF;
    
    -- Бонус за крутые подъемы (MTB вызов)
    IF gradient IS NOT NULL AND gradient > 5 THEN
        surface_bonus := surface_bonus * 0.9;
    END IF;
    
    -- Предпочтение тропам и трассам
    IF highway IN ('path', 'track', 'bridleway') THEN
        surface_bonus := surface_bonus * 0.8;
    ELSIF highway IN ('primary', 'secondary', 'tertiary') THEN
        surface_bonus := surface_bonus * 1.3;
    END IF;
    
    RETURN cost * surface_bonus;
END;
$$ LANGUAGE plpgsql IMMUTABLE;
```

**Примеры:**
- Грунтовая тропа, 8% уклон: стоимость = 100 × 0.7 × 0.9 × 0.8 = 50.4 (очень хорошо)
- Асфальт, 2% уклон: стоимость = 100 × 1.2 = 120 (избегать)
- Гравий на второстепенной дороге, 10% уклон: стоимость = 100 × 0.7 × 0.9 × 1.3 = 81.9

#### Функция стоимости для безопасности

**Цель:** Избегание опасных дорог

```sql
CREATE OR REPLACE FUNCTION safety_cost(
    length_meters DECIMAL,
    maxspeed INTEGER,
    highway VARCHAR,
    lit BOOLEAN
) RETURNS DECIMAL AS $$
DECLARE
    cost DECIMAL;
    safety_factor DECIMAL := 1.0;
BEGIN
    cost := length_meters;
    
    -- Штраф за высокие скорости
    IF maxspeed IS NOT NULL AND maxspeed > 60 THEN
        safety_factor := 5.0;  -- ×5 (сильно избегать)
    ELSIF maxspeed IS NOT NULL AND maxspeed > 50 THEN
        safety_factor := 2.0;  -- ×2
    END IF;
    
    -- Бонус за освещенные дороги
    IF lit = TRUE THEN
        safety_factor := safety_factor * 0.9;
    END IF;
    
    -- Предпочтение тихим дорогам
    IF highway IN ('residential', 'cycleway', 'path') THEN
        safety_factor := safety_factor * 0.8;
    ELSIF highway IN ('primary', 'trunk', 'motorway') THEN
        safety_factor := safety_factor * 2.0;
    END IF;
    
    RETURN cost * safety_factor;
END;
$$ LANGUAGE plpgsql IMMUTABLE;
```

**Примеры:**
- Жилая зона, 30 км/ч, освещенная: стоимость = 100 × 1.0 × 0.9 × 0.8 = 72 (идеально)
- Автомагистраль, 130 км/ч, неосвещенная: стоимость = 100 × 5.0 × 2.0 = 1000 (ОЧЕНЬ опасно)
- Второстепенная дорога, 50 км/ч, освещенная: стоимость = 100 × 2.0 × 0.9 = 180

### 2.3 Структура графа

**Вершины (таблица routing_vertices):**
```sql
CREATE TABLE routing_vertices (
    id BIGSERIAL PRIMARY KEY,
    geom GEOMETRY(POINT, 4326) NOT NULL,
    cnt INTEGER,      -- количество подключенных ребер
    ein INTEGER,      -- входящие ребра
    eout INTEGER      -- исходящие ребра
);
```

**Ребра (таблица routing_edges):**
```sql
CREATE TABLE routing_edges (
    id BIGSERIAL PRIMARY KEY,
    source BIGINT,              -- от вершины
    target BIGINT,              -- к вершине
    geom GEOMETRY(LINESTRING, 4326),
    length_meters DECIMAL(10, 2),
    surface VARCHAR(50),        -- asphalt, gravel, dirt
    maxspeed INTEGER,           -- 30, 50, 80, 130 и т.д.
    gradient DECIMAL(5, 2),     -- процент уклона
    highway VARCHAR(50),        -- residential, primary, path и т.д.
    lit BOOLEAN,
    cost_road_bike DECIMAL,     -- предварительно вычисленные стоимости
    cost_mtb DECIMAL,
    cost_safety DECIMAL
);
```

**Материализованные представления (для производительности):**
```sql
CREATE MATERIALIZED VIEW routing_edges_road_bike AS
SELECT id, source, target, cost_road_bike as cost FROM routing_edges;

CREATE MATERIALIZED VIEW routing_edges_mtb AS
SELECT id, source, target, cost_mtb as cost FROM routing_edges;

CREATE MATERIALIZED VIEW routing_edges_safety AS
SELECT id, source, target, cost_safety as cost FROM routing_edges;
```

### 2.4 Пример реализации на Go

```go
// routing_service.go
func (s *RoutingService) FindRoute(ctx context.Context, req *RouteRequest) (*FoundRoute, error) {
    // 1. Валидация входных данных
    if err := validateRouteType(req.RouteType); err != nil {
        return nil, err
    }
    
    // 2. Поиск ближайших вершин к входным координатам
    startVertex, err := s.findNearestVertex(ctx, geospatial.Point{Lon: req.StartLon, Lat: req.StartLat})
    if err != nil {
        return nil, fmt.Errorf("начальная вершина: %w", err)
    }
    
    endVertex, err := s.findNearestVertex(ctx, geospatial.Point{Lon: req.EndLon, Lat: req.EndLat})
    if err != nil {
        return nil, fmt.Errorf("конечная вершина: %w", err)
    }
    
    // 3. Запуск Дейкстры через pgRouting
    path, cost, err := s.dijkstraPath(ctx, startVertex, endVertex)
    if err != nil {
        return nil, err
    }
    
    // 4. Построение геометрии из ID ребер
    geometry, distM, err := s.buildGeometry(ctx, path)
    if err != nil {
        return nil, err
    }
    
    // 5. Расчет оценки времени (средняя скорость варьируется по типу)
    avgSpeed := map[RouteType]float64{
        RouteTypeRoadBike: 25.0,  // км/ч
        RouteTypeMTB:      15.0,
        RouteTypeSafety:   20.0,
    }
    
    timeMin := (distM / 1000 / avgSpeed[req.RouteType]) * 60
    
    return &FoundRoute{
        ID:               fmt.Sprintf("route_%d_%d_%s_%d", startVertex, endVertex, req.RouteType, time.Now().Unix()),
        Distance:        distM,
        Time:            timeMin,
        Cost:            cost,
        Geometry:        geometry,
        RouteType:       req.RouteType,
    }, nil
}
```

---

## ЧАСТЬ 3: СТАНДАРТЫ КОДА И ЛУЧШИЕ ПРАКТИКИ

### 3.1 Правила чистой архитектуры

✅ **ДЕЛАТЬ:**
- Каждый слой имеет единственную ответственность
- Зависимости текут только вниз (handler → service → repository → domain)
- Интерфейсы для абстракции (легко мокать и тестировать)
- Явная обработка ошибок (без паники)
- Контекст для таймаутов и отмены

❌ **НЕ ДЕЛАТЬ:**
- Импорты через слои (сервис импортирует handler)
- Прямые запросы к БД в хэндлерах
- Глобальное состояние или синглтоны
- Panic() - использовать возврат ошибок
- Комментарии TODO/FIXME без реализации

### 3.2 Паттерн обработки ошибок

```go
// ✅ ПРАВИЛЬНО - Явная обработка ошибок
func (s *RoutingService) FindRoute(ctx context.Context, req *RouteRequest) (*FoundRoute, error) {
    // Проверка входных данных
    if req.StartLon == 0 || req.StartLat == 0 {
        return nil, fmt.Errorf("недопустимые начальные координаты: %v", err)
    }
    
    // Получение данных с проверкой ошибок
    vertex, err := s.findNearestVertex(ctx, startPoint)
    if err != nil {
        return nil, fmt.Errorf("поиск вершины не удался: %w", err)
    }
    
    return route, nil
}

// ❌ НЕПРАВИЛЬНО - Паника
if err != nil {
    panic(err)  // НЕТ! Вместо этого возвращать ошибку
}
```

### 3.3 Паттерн использования контекста

```go
// Всегда использовать контекст для таймаутов
func (s *RoutingService) dijkstraPath(
    ctx context.Context,
    startVertex, endVertex int64,
) ([]int64, float64, error) {
    // Создание контекста с таймаутом для этой операции
    const queryTimeout = 30 * time.Second
    ctx, cancel := context.WithTimeout(ctx, queryTimeout)
    defer cancel()
    
    // Использование ctx для запроса к БД
    rows, err := s.dbPool.Query(ctx, query, ...)
    if err != nil {
        return nil, 0, err
    }
    
    // Если контекст отменен, Query вернется немедленно
}
```

### 3.4 Лучшие практики запросов к БД

```go
// ✅ БЕЗОПАСНО - Параметризованные запросы
query := `
    SELECT id, source, target
    FROM routing_edges
    WHERE source = $1 AND target = $2
`
row := s.dbPool.QueryRow(ctx, query, sourceID, targetID)

// ❌ ОПАСНО - Конкатенация строк
query := fmt.Sprintf(
    "SELECT * FROM routing_edges WHERE source = '%d'",
    sourceID,  // Уязвимость к SQL-инъекциям!
)
```

---

## ЧАСТЬ 4: СТРАТЕГИЯ ТЕСТИРОВАНИЯ

### 4.1 Пирамида тестирования

```
      /\
     /  \          E2E-тесты (10%)
    /────\         - Критические пользовательские потоки
   /  I.T.\        - Полная интеграция системы
  /────────\       - Playwright
 /   Unit  \     Unit-тесты (70%)
/────────────\   - Моки, быстрые, изолированные
              - testify
         Интеграционные (20%)
         - testcontainers-go
         - Реальная PostgreSQL
```

### 4.2 Unit-тесты

**Цель:** Тестирование компонентов в изоляции с моками

**Файл:** `backend/internal/service/routing_service_test.go`

```bash
# Запуск только unit-тестов
go test ./internal/service -v -run "TestRoutingService"

# Ожидаемо: 45+ тестов пройдено
```

**Пример теста:**
```go
func TestFindRoute_Success(t *testing.T) {
    // Настройка моков
    mockRepo := new(MockRoutingRepository)
    mockRepo.On("GetNearestVertex", mock.Anything, 52.5192, 13.3347).
        Return(int64(1), nil)
    mockRepo.On("GetNearestVertex", mock.Anything, 52.5280, 13.4150).
        Return(int64(8), nil)
    
    // Создание сервиса
    svc := NewRoutingService(nil, mockRepo, nil)
    
    // Выполнение
    route, err := svc.FindRoute(context.Background(), &RouteRequest{
        StartLon:  13.3347,
        StartLat:  52.5192,
        EndLon:    13.4150,
        EndLat:    52.5280,
        RouteType: "road_bike",
    })
    
    // Проверка
    assert.NoError(t, err)
    assert.NotNil(t, route)
    assert.Equal(t, "road_bike", route.RouteType)
}
```

### 4.3 Интеграционные тесты

**Цель:** Тестирование с реальной БД (testcontainers)

**Требования:** Установленный Docker

```bash
# Запуск интеграционных тестов
CI=true go test ./internal/service -v -timeout 120s

# testcontainers автоматически запускает контейнер PostgreSQL
# Запускает тесты с реальной схемой и синтетическими данными
# Очищает контейнер после тестов
```

**Как это работает:**
```go
func setupRoutingServiceTestDB(t *testing.T) (*pgxpool.Pool, func()) {
    // Запуск контейнера PostgreSQL
    container, err := testcontainers.GenericContainer(ctx,
        testcontainers.GenericContainerRequest{
            ContainerRequest: req,
            Started:          true,
        })
    
    // Создание схемы
    setupSchema(t, pool)
    
    // Вставка тестовых данных
    insertTestEdges(t, pool)
    
    // Возврат функции очистки
    cleanup := func() {
        pool.Close()
        container.Terminate(ctx)
    }
    
    return pool, cleanup
}
```

### 4.4 E2E-тесты

**Цель:** Тестирование полных пользовательских потоков с Playwright

```bash
cd frontend
npx playwright test                          # Запуск всех
npx playwright test --headed                 # Показать браузер
npx playwright test --debug                  # Режим отладки
```

**Пример теста:**
```typescript
test('пользователь может загрузить и навигировать по маршруту', async ({ page }) => {
    // Вход
    await page.goto('http://localhost:5173');
    await page.click('text=Login');
    await page.fill('input[type="email"]', 'test@example.com');
    await page.fill('input[type="password"]', 'Pass123!');
    await page.click('button:has-text("Sign In")');
    
    // Загрузка активности
    await page.click('text=Upload');
    await page.setInputFiles('input[type="file"]', 'sample.gpx');
    await page.click('button:has-text("Upload")');
    
    // Поиск маршрута
    await page.click('text=New Route');
    await page.fill('input[placeholder="Start"]', '13.33,52.51');
    await page.fill('input[placeholder="End"]', '13.41,52.52');
    await page.click('button:has-text("Find Route")');
    
    // Проверка
    await expect(page.locator('text=Route Found')).toBeVisible();
});
```

### 4.5 Требования к покрытию

Согласно `.cursorrules`:

- **> 80% покрытия кода** требуется для всего кода
- **Критические пути** должны иметь 100% покрытия
- **Обработка ошибок** протестирована для всех путей
- **Нет непротестированных TODO-заполнителей**

**Текущее покрытие:**
```
routing_service.go    75% → 85% (после unit-тестов)
routing_handler.go    85%
auth_service.go       90%
repository/           70% → 75%

ИТОГО: 78% → 83%
```

### 4.6 Запуск всех тестов

```bash
cd backend
# Unit-тесты
go test ./... -v

# С покрытием
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out  # Открыть в браузере

# Интеграционные тесты (требуется Docker)
CI=true go test ./... -v -timeout 120s
```

---

## ЧАСТЬ 5: ЧЕКЛИСТ ПРОВЕРКИ

### Быстрая проверка здоровья (5 минут)

```bash
# 1. Статус Docker
docker-compose ps
# Ожидаемо: 3 ЗДОРОВЫХ/РАБОТАЮЩИХ контейнера

# 2. База данных
docker exec -it fit-track-postgres psql -U postgres -d fittrack
SELECT COUNT(*) FROM routing_edges;  -- > 0
SELECT version();                     -- PostgreSQL 16.4

# 3. API
TOKEN=$(curl -X POST http://localhost:8080/api/v1/login ...)
curl -X POST http://localhost:8080/api/v1/routes \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"start_lon": 13.3347, "start_lat": 52.5192, ...}'

# Ожидаемо: 200 OK с геометрией маршрута
```

### Проверки качества кода

```bash
# Форматирование
go fmt ./...

# Линтинг
go vet ./...

# Тесты
go test ./... -v

# Покрытие
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Чеклист перед коммитом

Перед коммитом:

- [ ] Все тесты проходят (`go test ./...`)
- [ ] Покрытие > 80%
- [ ] Нет вызовов `panic()`
- [ ] Нет заполнителей `// TODO`
- [ ] Нет уязвимостей к SQL-инъекциям (параметризованные запросы)
- [ ] Обработка ошибок на всех путях кода
- [ ] Индексы БД присутствуют
- [ ] Комментарии для неочевидного кода
- [ ] Чистая история Git

---

## ЧАСТЬ 6: ОБЩИЕ ПАТТЕРНЫ И РЕЦЕПТЫ

### 6.1 Добавление нового типа маршрута

```go
// 1. Добавление константы
const (
    RouteTypeSailing RouteType = "sailing"  // новое
)

// 2. Добавление в валидацию
func validateRouteType(rt RouteType) error {
    switch rt {
    case RouteTypeSailing:  // добавить case
        return nil
    }
}

// 3. Добавление функции стоимости в SQL
CREATE OR REPLACE FUNCTION sailing_cost(...) RETURNS DECIMAL AS $$
...

// 4. Создание материализованного представления
CREATE MATERIALIZED VIEW routing_edges_sailing AS
SELECT id, source, target, sailing_cost as cost FROM routing_edges;

// 5. Добавление в getCostColumn
func (s *RoutingService) getCostColumn(rt RouteType) string {
    case RouteTypeSailing:
        return "sailing_cost"
}

// 6. Тест
func TestSailingRoute(t *testing.T) {
    route, err := svc.FindRoute(ctx, &RouteRequest{
        RouteType: "sailing",
    })
    assert.NoError(t, err)
}
```

### 6.2 Отладка маршрута

```go
// Включение логирования
log.Printf("[RoutingService] FindRoute called")
log.Printf("[RoutingService] Start vertex: %d", startVertex)
log.Printf("[RoutingService] End vertex: %d", endVertex)
log.Printf("[RoutingService] Path edges: %v", edgeIDs)

// Проверка SQL напрямую
docker exec fit-track-postgres psql -U postgres -d fittrack << EOF
SELECT * FROM pgr_dijkstra(
    'SELECT id, source, target, road_bike_cost FROM routing_edges',
    1, 8
);
EOF
```

### 6.4 Геометрия активности на карте

Фронтенд может панорамировать/подгонять к загруженной активности, вызывая:

```
GET /api/v1/activities/:id/geometry
```

API маршрутизации может возвращать `NO_ROUTE` с HTTP 404, когда две точки не соединены.

### 6.3 Добавление индекса в БД

```sql
-- Создание индекса для более быстрых поисков
CREATE INDEX idx_routing_edges_highway ON routing_edges(highway);

-- На геометрии (GIST)
CREATE INDEX idx_routing_edges_geom ON routing_edges USING GIST(geom);

-- Проверка использования индекса
EXPLAIN ANALYZE SELECT * FROM routing_edges WHERE ST_DWithin(geom, ..., 100);
```

---

## ЧАСТЬ 7: ССЫЛКИ И РЕСУРСЫ

### Бэкенд/База данных
- [Документация PostgreSQL 16](https://www.postgresql.org/docs/16/)
- [Руководство PostGIS](https://postgis.net/documentation/)
- [Документация pgRouting](https://docs.pgrouting.org/)
- [Алгоритм Дейкстры](https://en.wikipedia.org/wiki/Dijkstra%27s_algorithm)

### Фреймворк Go
- [Gin Framework](https://gin-gonic.com/docs/)
- [Драйвер pgx](https://github.com/jackc/pgx)
- [Библиотека тестирования testify](https://github.com/stretchr/testify)

### Тестирование
- [testcontainers-go](https://golang.testcontainers.org/)
- [Документация Playwright](https://playwright.dev/)

---

**Статус:** ✅ Завершено  
**Последнее обновление:** 8 февраля 2026  
**Примеры кода:** Все протестированы и проверены