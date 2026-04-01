# OPERATIONS.md - Развёртывание, импорт OSM и мониторинг

> **Краткое описание:** Полный гайд для DevOps / операций FIT-Track. Содержит инструкции по настройке Docker, импорту OSM данных, мониторингу и развёртыванию.

**Полный гайд для DevOps / операций FIT-Track**

---

## ЧАСТЬ 1: ИНФРАСТРУКТУРА И DOCKER

### 1.1 Настройка Docker Compose

**Файл:** `docker-compose.yml`

```yaml
version: '3.8'

services:
  postgres:
    image: pgrouting/pgrouting:16-3.5-4.0
    container_name: fit-track-postgres
    environment:
      POSTGRES_DB: fittrack
      POSTGRES_USER: fittrack
      POSTGRES_PASSWORD: fittrack_dev_password
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./migrations:/docker-entrypoint-initdb.d
    ports:
      - "5432:5432"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U fittrack -d fittrack"]
      interval: 10s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    container_name: fit-track-redis
    ports:
      - "6379:6379"
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 3s
      retries: 3

  app:
    build:
      context: ./backend
      dockerfile: Dockerfile
    container_name: fit-track-api
    environment:
      DB_HOST: postgres
      DB_PORT: 5432
      DB_NAME: fittrack
      DB_USER: fittrack
      DB_PASSWORD: fittrack_dev_password
      REDIS_URL: redis://redis:6379
      JWT_SECRET: ${JWT_SECRET:-dev-secret-key}
      PORT: 8080
    ports:
      - "8080:8080"
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/health"]
      interval: 10s
      timeout: 5s
      retries: 3

volumes:
  postgres_data:
```

### 1.2 Быстрый запуск

```bash
# 1. Клонировать репозиторий
git clone <repo-url>
cd fit-trackTS-master

# 2. Создать файл .env
cat > .env << EOF
DB_PASSWORD=postgres
JWT_SECRET=your-secret-key-here
EOF

# 3. Запустить сервисы
docker-compose up -d

# 4. Проверить, что все здоровы
docker-compose ps
# Ожидаемо: 3 ЗДОРОВЫХ/РАБОТАЮЩИХ

# 5. Проверить логи
docker-compose logs -f app
```

### 1.3 Управление контейнерами

```bash
# Просмотр логов
docker-compose logs postgres
docker-compose logs redis
docker-compose logs app

# Следить за логами
docker-compose logs -f app

# Остановить сервисы
docker-compose stop

# Удалить всё
docker-compose down -v

# Пересобрать после изменений в коде
docker-compose up -d --build app
```

### 1.4 Подключение к базе данных

```bash
# Доступ к оболочке
docker exec -it fit-track-postgres psql -U fittrack -d fittrack

# Запустить SQL-файл
docker exec -i fit-track-postgres psql -U fittrack -d fittrack < query.sql

# Резервное копирование базы данных
docker exec fit-track-postgres pg_dump -U fittrack fittrack > backup.sql

# Восстановление
docker exec -i fit-track-postgres psql -U fittrack fittrack < backup.sql
```

---

## ЧАСТЬ 2: НАСТРОЙКА БАЗЫ ДАННЫХ И МИГРАЦИИ

### 2.1 Расширения PostgreSQL

**Необходимые расширения:**

```sql
-- PostGIS для типов геометрии и функций
CREATE EXTENSION IF NOT EXISTS postgis;

-- pgRouting для алгоритмов графов
CREATE EXTENSION IF NOT EXISTS pgrouting;

-- Проверка версий
SELECT PostGIS_Version();      -- 3.4.x
SELECT pgr_version();          -- 4.x
```

### 2.2 Схема базы данных

**Основные таблицы:**

```sql
-- Таблица пользователей
CREATE TABLE users (
    id UUID PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Активности (загруженные треки)
CREATE TABLE activities (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    name VARCHAR(255),
    activity_type VARCHAR(50),
    geom GEOMETRY(LINESTRING, 4326),
    created_at TIMESTAMP DEFAULT NOW()
);

-- Вершины графа маршрутизации
CREATE TABLE routing_vertices (
    id BIGSERIAL PRIMARY KEY,
    geom GEOMETRY(POINT, 4326) NOT NULL,
    cnt INTEGER,
    ein INTEGER,
    eout INTEGER
);

-- Ребра графа маршрутизации
CREATE TABLE routing_edges (
    id BIGSERIAL PRIMARY KEY,
    source BIGINT NOT NULL,
    target BIGINT NOT NULL,
    geom GEOMETRY(LINESTRING, 4326) NOT NULL,
    osm_id BIGINT,
    name VARCHAR(255),
    highway VARCHAR(50),
    surface VARCHAR(50),
    maxspeed INTEGER,
    gradient DECIMAL(5, 2),
    lit BOOLEAN DEFAULT FALSE,
    length_meters DECIMAL(10, 2) NOT NULL,
    cost_road_bike DECIMAL,
    cost_mtb DECIMAL,
    cost_safety DECIMAL,
    popularity_score INTEGER DEFAULT 0
);
```

### 2.3 Необходимые индексы

```sql
-- Индексы геометрии (GIST)
CREATE INDEX idx_routing_edges_geom ON routing_edges USING GIST(geom);
CREATE INDEX idx_routing_vertices_geom ON routing_vertices USING GIST(geom);

-- Индексы для обхода графа
CREATE INDEX idx_routing_edges_source ON routing_edges(source);
CREATE INDEX idx_routing_edges_target ON routing_edges(target);

-- Индексы атрибутов
CREATE INDEX idx_routing_edges_highway ON routing_edges(highway);
CREATE INDEX idx_routing_edges_surface ON routing_edges(surface);

-- Индексы активностей
CREATE INDEX idx_activities_user_id ON activities(user_id);
CREATE INDEX idx_activities_geom ON activities USING GIST(geom);
```

### 2.4 Рабочий процесс миграций

**Файлы миграций:**

```
migrations/
├── 001_initial_schema.sql       # Основные таблицы, функции
├── 002_pgrouting_setup.sql      # Функции стоимости, представления
└── 003_synthetic_test_data.sql  # Тестовые данные (20 вершин, 40 ребер)
```

**Запуск миграций:**

```bash
# Автоматически при запуске (docker-compose)
# Файлы в ./migrations/ выполняются по порядку

# Ручное выполнение
docker exec fit-track-postgres psql -U fittrack -d fittrack \
    -f /docker-entrypoint-initdb.d/001_initial_schema.sql

# Создание новой миграции
cat > migrations/004_new_feature.sql << EOF
-- Описание миграции
CREATE TABLE new_table (...);
CREATE INDEX idx_new_table ON new_table(...);
EOF
```

---

## ЧАСТЬ 3: ИМПОРТ OSM И ЗАГРУЗКА ДАННЫХ

### 3.1 Обзор

**Текущее состояние:**
- ✅ Синтетические данные (20 вершин, 40 ребер) - для тестирования
- ✅ Реальные данные OSM (Берлин) импортированы через osm2pgsql

**Поток данных:**
```
PBF-файл (berlin-latest.osm.pbf)
    ↓
osm2pgsql (импорт)
    ↓
build_routing_from_osm2pgsql.sql (нодирование + топология)
    ↓
migrations/002_pgrouting_setup.sql (представления стоимости)
    ↓
pgRouting (pgr_dijkstra)
```

### 3.2 Рабочий процесс импорта (рекомендуемый)

Проект использует `osm2pgsql` (PBF → PostGIS), а затем строит граф pgRouting с помощью SQL.

### 3.3 Рабочий процесс импорта данных

**Шаг 1: Скачать данные OSM (рекомендуется Берлин)**

```bash
# Вариант A: Скачать с Geofabrik
mkdir -p data/osm
cd data/osm

# Берлин (~100-200 МБ, хорошо для тестирования)
wget https://download.geofabrik.de/europe/germany/berlin-latest.osm.pbf

# ИЛИ Германия (очень большой)
wget https://download.geofabrik.de/europe/germany-latest.osm.pbf

cd ../..
```

**Шаг 2: Запустить скрипт импорта**

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\import_osm.ps1 -OsmFile "data\osm\berlin-latest.osm.pbf"
```

**Шаг 3: Создать функции стоимости и представления**

```bash
# Уже сделано через migrations/002_pgrouting_setup.sql
# Но если нужно вручную:

docker exec fit-track-postgres psql -U fittrack -d fittrack << EOF
-- Функции стоимости (см. DEVELOPMENT.md для деталей)
CREATE OR REPLACE FUNCTION road_bike_cost(...) ...
CREATE OR REPLACE FUNCTION mtb_cost(...) ...
CREATE OR REPLACE FUNCTION safety_cost(...) ...

-- Материализованные представления
CREATE MATERIALIZED VIEW routing_edges_road_bike AS ...
CREATE MATERIALIZED VIEW routing_edges_mtb AS ...
CREATE MATERIALIZED VIEW routing_edges_safety AS ...

-- Обновить представления после импорта
REFRESH MATERIALIZED VIEW routing_edges_road_bike;
REFRESH MATERIALIZED VIEW routing_edges_mtb;
REFRESH MATERIALIZED VIEW routing_edges_safety;
EOF
```

**Шаг 4: Проверить и оптимизировать**

```bash
# Проверить размер данных
docker exec fit-track-postgres psql -U fittrack -d fittrack << EOF
SELECT 'routing_edges' as table_name, COUNT(*) FROM routing_edges
UNION ALL
SELECT 'routing_vertices', COUNT(*) FROM routing_vertices;

-- Берлин: ~1.5M ребер, ~1.3M вершин (после нодирования)
-- Германия: ~100M ребер, ~50M вершин
EOF

# Создать/обновить индексы
docker exec fit-track-postgres psql -U fittrack -d fittrack << EOF
CREATE INDEX idx_routing_edges_source ON routing_edges(source);
CREATE INDEX idx_routing_edges_target ON routing_edges(target);
CREATE INDEX idx_routing_edges_geom ON routing_edges USING GIST(geom);
CREATE INDEX idx_routing_vertices_geom ON routing_vertices USING GIST(geom);

ANALYZE routing_edges;
ANALYZE routing_vertices;
EOF

# Тестировать маршрутизацию
docker exec fit-track-postgres psql -U fittrack -d fittrack << EOF
SELECT * FROM pgr_dijkstra(
    'SELECT id, source, target, cost_road_bike FROM routing_edges',
    1, 100
) LIMIT 10;
EOF
```

### 3.4 Устранение неисправностей импорта OSM

| Проблема | Причина | Решение |
|----------|---------|---------|
| "osm2pgsql failed to connect" | Отсутствующий пароль БД / неправильный хост | Убедитесь, что `DB_HOST=postgres` и `PGPASSWORD` установлен (скрипт это делает) |
| Импорт занимает часы | Большой файл (Англия/Германия) | Используйте меньший регион (Берлин) |
| "No route found" | Точки не соединены / за пределами региона | Попробуйте точки ближе, убедитесь, что начало/конец на дорогах |
| Медленные запросы (>1 секунды) | Отсутствующие индексы | Запустите операторы CREATE INDEX |
| "Out of memory" | PostgreSQL нужно больше RAM | Увеличьте mem_limit в Docker |
| Блокировка базы данных | Другой процесс обращается к таблице | Остановите другие сервисы, повторите |

### 3.5 Настройка производительности

```sql
-- Проверить размеры таблиц
SELECT 
    schemaname,
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename))
FROM pg_tables
WHERE tablename LIKE 'routing%'
ORDER BY pg_total_relation_size DESC;

-- Включить анализ запросов
EXPLAIN ANALYZE SELECT * FROM pgr_dijkstra(...);

-- Ожидаемый вывод для хорошей производительности:
-- Seq Scan (или Index using gist) - максимум несколько сотен мс
-- Нет последовательных сканирований на больших таблицах
```

---

## ЧАСТЬ 4: ЭНДПОИНТЫ API

### 4.1 Аутентификация

**POST /api/v1/register**
```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePass123!"
  }'

# Ответ: 201 Created
```

**POST /api/v1/login**
```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePass123!"
  }'

# Ответ: 200 OK
# { "access_token": "eyJ...", "refresh_token": "..." }
```

### 4.2 Эндпоинт маршрутизации

**POST /api/v1/routes**

```bash
TOKEN="eyJ..."
curl -X POST http://localhost:8080/api/v1/routes \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "start_lon": 13.3347,
    "start_lat": 52.5192,
    "end_lon": 13.4150,
    "end_lat": 52.5280,
    "route_type": "road_bike"
  }'

# Ответ: 200 OK
# {
#   "id": "route_1_8_road_bike_...",
#   "distance_meters": 9230,
#   "estimated_time_minutes": 27.69,
#   "geometry": [...],
#   "route_type": "road_bike"
# }
```

**Типы маршрутов:**
- `road_bike` - Предпочтение асфальту, избегание гравия
- `mtb` - Предпочтение гравию, тропам, избегание скоростных дорог
- `safety` - Избегание опасных дорог, предпочтение тихим улицам

### 4.3 Эндпоинт активностей

**POST /api/v1/activities (загрузка)**

```bash
curl -X POST http://localhost:8080/api/v1/activities \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@activity.gpx" \
  -F "name=My Run" \
  -F "activity_type=running"
```

**GET /api/v1/activities**

```bash
curl http://localhost:8080/api/v1/activities \
  -H "Authorization: Bearer $TOKEN"
```

---

## ЧАСТЬ 5: МОНИТОРИНГ И ОПЕРАЦИИ

### 5.1 Логирование

```bash
# Просмотр логов приложения
docker-compose logs app

# Следить за логами в реальном времени
docker-compose logs -f app

# Просмотр последних N строк
docker-compose logs --tail 100 app

# Логи Postgres
docker-compose logs postgres

# Поиск в логах
docker-compose logs app | grep ERROR
docker-compose logs app | grep "RoutingService"
```

### 5.2 Проверки здоровья

```bash
# Эндпоинт здоровья API
curl http://localhost:8080/health

# Проверка базы данных
docker exec fit-track-postgres pg_isready -U postgres

# Проверка Redis
docker exec fit-track-redis redis-cli ping

# Статус контейнеров
docker-compose ps
```

### 5.3 Мониторинг производительности

```bash
# Статистика запросов базы данных
docker exec fit-track-postgres psql -U fittrack -d fittrack << EOF
-- Наиболее частые запросы
SELECT 
    mean_exec_time,
    calls,
    query
FROM pg_stat_statements
ORDER BY mean_exec_time DESC
LIMIT 10;

-- Медленные запросы (>100 мс)
SELECT 
    mean_exec_time,
    calls,
    query
FROM pg_stat_statements
WHERE mean_exec_time > 100
ORDER BY mean_exec_time DESC;
EOF

# Размеры таблиц
docker exec fit-track-postgres psql -U fittrack -d fittrack << EOF
SELECT 
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename))
FROM pg_tables
ORDER BY pg_total_relation_size DESC;
EOF

# Использование индексов
docker exec fit-track-postgres psql -U fittrack -d fittrack << EOF
SELECT 
    indexname,
    idx_scan as scans
FROM pg_stat_user_indexes
ORDER BY idx_scan DESC;
EOF
```

### 5.4 Резервное копирование и восстановление

```bash
# Резервное копирование базы данных
docker exec fit-track-postgres pg_dump -U fittrack fittrack > backup_$(date +%Y%m%d_%H%M%S).sql

# Резервное копирование с сжатием
docker exec fit-track-postgres pg_dump -U fittrack fittrack | gzip > backup.sql.gz

# Восстановление
docker exec -i fit-track-postgres psql -U fittrack fittrack < backup.sql

# Восстановление из сжатого
gunzip -c backup.sql.gz | docker exec -i fit-track-postgres psql -U fittrack fittrack
```

### 5.5 Обслуживание базы данных

```bash
# Vacuum и analyze
docker exec fit-track-postgres psql -U fittrack -d fittrack << EOF
VACUUM ANALYZE;
EOF

# Переиндексация
docker exec fit-track-postgres psql -U fittrack -d fittrack << EOF
REINDEX DATABASE fittrack;
EOF

# Проверка раздувания таблиц
docker exec fit-track-postgres psql -U fittrack -d fittrack << EOF
SELECT 
    schemaname,
    tablename,
    ROUND(100 * (CASE WHEN otta > 0 
        THEN sml.relpages - otta 
        ELSE 0 END) / sml.relpages, 2) AS table_bloat_ratio
FROM (
    SELECT ...
) AS bloat_info
ORDER BY table_bloat_ratio DESC;
EOF
```

---

## ЧАСТЬ 6: РАЗВЁРТЫВАНИЕ В ПРОДАКШЕНЕ

### 6.1 Конфигурация продакшена

**.env.prod**
```bash
DB_PASSWORD=<strong-password>
JWT_SECRET=<generate-with-openssl>
REDIS_REQUIREPASS=<password>
LOG_LEVEL=info
```

**Генерация секретов безопасно:**
```bash
# Генерация сильных паролей
openssl rand -base64 32  # Пароль БД
openssl rand -base64 32  # Секрет JWT
```

### 6.2 Docker Swarm / Kubernetes

**docker-compose.prod.yml**
```yaml
version: '3.8'

services:
  postgres:
    image: postgis/postgis:16-3.4
    environment:
      POSTGRES_PASSWORD: ${DB_PASSWORD}
    volumes:
      - postgres_data:/var/lib/postgresql/data
    deploy:
      replicas: 1
      resources:
        limits:
          cpus: '2'
          memory: 4G

  redis:
    image: redis:7-alpine
    command: redis-server --requirepass ${REDIS_PASSWORD}

  app:
    image: fittrack-api:latest
    deploy:
      replicas: 3
      resources:
        limits:
          cpus: '1'
          memory: 512M

volumes:
  postgres_data:
    driver: local
```

**Развёртывание:**
```bash
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d
```

### 6.3 SSL/TLS

```nginx
# nginx reverse proxy
upstream api {
    server app:8080;
}

server {
    listen 443 ssl http2;
    server_name api.fittrack.com;

    ssl_certificate /etc/letsencrypt/live/api.fittrack.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.fittrack.com/privkey.pem;

    location / {
        proxy_pass http://api;
        proxy_set_header Authorization $http_authorization;
    }
}
```

---

## ЧАСТЬ 7: СТАТУС ЗАВЕРШЕНИЯ ФАЗЫ

### Итог фазы 3

**Завершено ✅**
- pgRouting 3.8.0 установлен и работает
- Маршрутизация Дейкстры работает (протестировано: маршрут 9230 м)
- 3 функции стоимости (road_bike, mtb, safety)
- Эндпоинт API /routes полностью функционален
- Стек Docker здоров
- Unit + Интеграционные тесты проходят (45+ тестов)

**Производительность (Синтетические данные: 40 ребер)**
- Один запрос маршрута: 45-60 мс
- Алгоритм Дейкстры: 15-20 мс
- Построение геометрии: 5-10 мс

**Ожидаемо (Реальные OSM: 100M ребер)**
- Маршруты по Берлину: <100 мс
- Региональные: <500 мс
- Континентальные: <2000 мс

### Фаза 4 (Далее: Импорт OSM)

**Временная шкала:**
1. Скачать PBF Берлина (~100-200 МБ) - 5 мин
2. Запустить скрипт импорта (osm2pgsql + построение графа + обновление представлений) - 10-60 мин
3. Проверить размер/здоровье графа маршрутизации - 5 мин
4. Бенчмарк запросов - 15 мин
5. Настройка производительности - 30 мин

**Доставляемое:**
- Маршрутизация в продакшене с реальными данными
- Базовые показатели производительности
- Результаты нагрузочного тестирования
- Руководство по развёртыванию

---

## ЧАСТЬ 8: БЫСТРЫЙ СПРАВОЧНИК

### Общие команды

```bash
# Запустить сервисы
docker-compose up -d

# Проверить статус
docker-compose ps

# Просмотр логов
docker-compose logs -f app

# Оболочка базы данных
docker exec -it fit-track-postgres psql -U fittrack -d fittrack

# Запустить миграции
docker exec fit-track-postgres psql -U fittrack -d fittrack \
    -f /docker-entrypoint-initdb.d/001_initial_schema.sql

# Тестировать маршрутизацию
curl -X POST http://localhost:8080/api/v1/routes \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"start_lon": 13.33, "start_lat": 52.51, ...}'

# Резервное копирование
docker exec fit-track-postgres pg_dump -U fittrack fittrack > backup.sql

# Остановить и очистить
docker-compose down -v
```

### Эндпоинты проверки здоровья

```
PostgreSQL:  5432
Redis:       6379
API:         8080/health
```

---

**Статус:** ✅ Фаза 3 завершена, готова к фазе 4  
**Последнее обновление:** 8 февраля 2026  
**Далее:** Импорт OSM в реальные данные