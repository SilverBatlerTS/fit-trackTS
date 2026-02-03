# FitTrack

FitTrack — масштабируемое приложение для трекинга активностей с умным роутингом, глобальной тепловой картой и удобной пользовательской панелью. Backend написан на Go с использованием PostgreSQL + PostGIS, frontend — на React + TypeScript и MapLibre.

## Архитектура и стек технологий

- Backend: Go 1.22+, Gin, pgx/v5, PostGIS, pgRouting
- Frontend: React 18, TypeScript, Vite, MapLibre GL JS
- База данных: PostgreSQL + PostGIS
- Кеширование: Redis (rate-limiting и кеширование тайлов)
- Dev: Docker Compose

## Быстрый старт

1. Запустите инфраструктуру:

```bash
docker compose up -d postgres redis
```

2. Запустите backend локально:

```bash
cd backend
go mod download
go run cmd/api/main.go
```

3. Запустите frontend:

```bash
cd frontend
npm install
npm run dev
```

API по умолчанию доступен по адресу `http://localhost:8080`, фронтенд — `http://localhost:5173`.

## Структура репозитория

Краткое описание основных папок:

```
fit-track/
├── backend/                    # Go backend (Clean Architecture)
│   ├── cmd/                    # Точки входа приложения
│   ├── internal/               # Внутренние пакеты (domain, service, repository и т.д.)
│   └── pkg/                    # Утилитарные пакеты (парсеры, jwt, geospatial)
├── frontend/                   # React фронтенд
├── migrations/                 # SQL-миграции
├── data/                       # Данные (OSM, загруженные файлы)
├── scripts/                    # Утилиты (импорт OSM и пр.)
├── docker-compose.yml
├── README.md
└── PROGRESS.md
```

## Тесты

- Backend: `cd backend && go test ./...`
- Frontend: `cd frontend && npm test`

## Логика и алгоритмы (кратко)

Ниже приведены основные концепции проекта, которые реализованы в кодовой базе.

### 1. Стоимости маршрутов (Routing Cost Functions)

Мультикритериальный роутинг использует разные функции стоимости для типов поездок (`road_bike`, `mtb`, `safety` и т.д.). Пример для `road_bike`:

```
cost = length_meters × surface_penalty × speed_penalty × gradient_penalty
```

### 2. Map Matching & Heatmap

- Map matching: для каждой точки активности ищем ближайшие ребра (`ST_DWithin`), выполняем перпендикулярную проекцию и выбираем минимальное расстояние. Увеличиваем `popularity_score` ребра.
- Качество: минимум 50% точек должны совпасть, средняя ошибка < 100м.

### 3. MVT Tile Generation

- Генерация векторных тайлов через PostGIS (`ST_AsMVT`) с проекцией в WebMercator и кодированием (delta, zigzag, varint).
- Кеширование тайлов в Redis, инвалидация при загрузке новых активностей.

### 4. Activity Parsing

- FIT/GPX/TCX → парсинг (Go), извлечение треков и метрик → запись в `activities` с геометрией LINESTRING.

### 5. Производительность

- GIST-индексы на геометриях, materialized views для предвычисления стоимостей, кеширование маршрутов и тайлов.

---

## Документация и прогресс

Главная развитая сводка прогресса и этапов проекта — в `PROGRESS.md`.

Если нужно, могу дополнительно поместить более подробную математическую выкладку обратно в отдельный файл, но по вашему заданию всё свёл в эти два файла: `README.md` (руководство + логика) и `PROGRESS.md` (статус).

---

docker compose exec postgres psql -U fittrack -d fittrack -f /docker-entrypoint-initdb.d/002_pgrouting_setup.sql
go mod download
go run cmd/api/main.go
License: MIT
