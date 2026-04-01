# FitTrack — интеллектуальный трекинг активностей и глобальная тепловая карта

> **Краткое описание:** FitTrack — геопространственная фитнес-платформа с умной маршрутизацией, глобальной тепловой картой и статистикой в реальном времени. Backend на Go 1.22 + Gin, Frontend на React + TypeScript, БД PostgreSQL 16 + PostGIS 3.4 + pgRouting 4.0.x.

**Масштабируемая геопространственная фитнес-платформа: умная маршрутизация, глобальная тепловая карта активностей и статистика в реальном времени.**

🚀 **Статус:** Фаза 4 (реальный OSM) ✅ | Маршрутизация ✅ | Загрузка активностей ✅  
📊 **Покрытие тестами:** geospatial 91.7% | jwt 90.5% | parser 61.7% | service 37.2%
🏗️ **Архитектура:** Go-бэкенд + React-фронтенд

---

## 📖 Быстрая навигация

- **[Быстрый старт](#быстрый-старт)** — запустить за 5 минут  
- **[Архитектура](#архитектура)** — дизайн системы и стек  
- **[Возможности](#-key-features)** — что реализовано  
- **[Разработка](#-testing)** — настройка и тестирование  
- **[Траблшутинг](#-troubleshooting)** — частые проблемы  
- **[Полная документация](./DOCUMENTATION.md)** — подробный справочник  

---

## 🚀 Быстрый старт

### Требования
- **Docker и Docker Compose** (для полного стека)  
- **Go 1.22+** (разработка бэкенда)  
- **Node.js 18+** (разработка фронтенда)  

### Вариант 1: полный стек через Docker
```bash
# 1. Запуск сервисов
docker-compose up -d postgres redis

# 2. Запуск бэкенда (в новом терминале)
cd backend
go run ./cmd/api

# 3. Запуск фронтенда (в другом терминале)
cd frontend
npm install && npm run dev
```

**URL:**  
- Фронтенд: http://localhost:5173  
- Бэкенд: http://localhost:8080  

### Импорт реального OSM (Берлин)
```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\import_osm.ps1 -OsmFile "data\osm\berlin-latest.osm.pbf"
```

### Вариант 2: только фронтенд
```bash
cd frontend && npm install && npm run dev
```

---

## 🏗️ Архитектура

### Бэкенд (100% Go)

```
┌─────────────────────────────────────┐
│ HTTP Entry Point (cmd/api)          │ Go - Gin Framework
├─────────────────────────────────────┤
│ HTTP Handlers (internal/handler)    │ Go - REST API routes
├─────────────────────────────────────┤
│ Business Logic (internal/service)   │ Go - Core algorithms
├─────────────────────────────────────┤
│ Data Access (internal/repository)   │ Go - PostgreSQL queries
├─────────────────────────────────────┤
│ Domain Models (internal/domain)     │ Go - Type definitions
├─────────────────────────────────────┤
│ Utilities (pkg/parser, pkg/jwt)     │ Go - File parsing, auth
├─────────────────────────────────────┤
│ Database & Cache                    │ PostgreSQL, Redis
└─────────────────────────────────────┘
```

### Фронтенд

- **React 18** + **TypeScript 5**  
- **Vite 5.4** (инструмент сборки)  
- **MapLibre GL JS** (векторные тайлы)  

---

## ✨ Возможности

✅ **Smart Routing** - pgRouting с мультикритериями (road_bike, mtb, safety) ⭐  
✅ **Activity Upload** - Парсинг GPX/FIT/TCX (асинхронный, неблокирующий)  
✅ **Global Heatmap** - Плотность в реальном времени с MVT-тайлами + кэширование Redis  
✅ **Map Matching** - Привязка GPS-трека к дорожной сети  
✅ **Authentication** - JWT-токены + хэширование паролей bcrypt  
✅ **Statistics** - Топ-10 улиц в сайдбаре (автообновление каждые 5 сек)  
✅ **Clean Architecture** - Handlers → Services → Repositories → Database  

---

## 📂 Структура бэкенда (чистый Go)

```
backend/
├── cmd/
│   ├── api/              # Точка входа HTTP-сервера
│   ├── debug-fit/        # Отладчик формата FIT
│   └── upload-fit-cli/   # CLI-инструмент для загрузки файлов
├── internal/
│   ├── handler/          # Обработчики HTTP-запросов
│   ├── service/          # Бизнес-логика
│   ├── repository/       # Слой доступа к данным
│   └── domain/           # Основные типы и интерфейсы
├── pkg/
│   ├── parser/           # Парсеры FIT, GPX, TCX
│   ├── geospatial/       # Привязка к карте, кодирование MVT
│   └── jwt/              # Управление токенами
├── go.mod & go.sum
└── Dockerfile
```

**Без внешних языков на бэкенде** — всё на Go ✅  

---

## 📊 Тестирование

**Покрытие:** geospatial 91.7% | jwt 90.5% | parser 61.7% | service 37.2%

```bash
# Все тесты
cd backend && go test ./...

# Только unit-тесты (без Docker)
go test ./pkg/... ./internal/service/...

# С покрытием
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out

# Фронтенд
cd frontend && npm run test:e2e
```

---

## 🛠️ CLI-инструменты

### CLI для загрузки активности (Go)

Загрузка FIT/GPX/TCX из командной строки:  

```bash
cd backend
go build -o upload-fit ./cmd/upload-fit-cli

# Загрузка активности
./upload-fit -token "JWT_TOKEN" -file activity.fit -sport road_bike
```

См. [backend/cmd/upload-fit-cli/README.md](./backend/cmd/upload-fit-cli/README.md) для полного использования.  

### Отладка FIT-парсера

Тестирование парсинга FIT-файла:  

```bash
cd backend
go run ./cmd/debug-fit/main.go activity.fit
```

---

## 📡 API (коротко)

### Health check
```
GET /health
→ {"service":"fittrack-api","status":"ok"}
```

### Аутентификация
```
POST /api/v1/auth/register
POST /api/v1/auth/login
POST /api/v1/auth/refresh
```

### Активности
```
POST   /api/v1/activities/upload        (multipart/form-data)
GET    /api/v1/activities               (нужен JWT)
GET    /api/v1/activities/:id           (нужен JWT)
GET    /api/v1/activities/:id/geometry  (нужен JWT)
DELETE /api/v1/activities/:id           (нужен JWT)
```

### Heatmap
```
GET /api/v1/heatmap/mvt/{z}/{x}/{y}  (MVT protobuf tiles)
GET /api/v1/heatmap/hot-edges?limit=10
GET /api/v1/heatmap/stats
```

---

## 🧪 Key Features Tested

| Фича | Тип | Тесты | Статус |
|------|-----|-------|--------|
| **FIT Parser** | Unit | 8+ | ✅ |
| **GPX Parser** | Unit | 12+ | ✅ |
| **TCX Parser** | Unit | 12+ | ✅ |
| **Map Matching** | Unit | 8+ | ✅ |
| **Activity Service** | Unit | 6+ | ✅ |
| **Auth Service** | Unit | 4+ | ✅ |
| **Heatmap Handler** | Unit | 5 | ✅ |
| **Activity Handler** | Integration | 3 | ✅ |
| **Frontend E2E** | Playwright | 3 specs | ✅ |

---

## 🚨 Траблшутинг

### Бэкенд не стартует
```bash
# Проверьте, что порт свободен
lsof -i :8080

# Старт “с нуля”
docker-compose down
docker-compose up -d postgres redis
cd backend && go run ./cmd/api
```

### Падают тесты
```bash
# Убедитесь, что Docker запущен
docker ps

# Запустите быстрые тесты (без Docker)
go test ./pkg/...
```

### Не отображается heatmap
1. Убедитесь, что зум ≥ 9  
2. Загрузите тестовый файл: `./upload-fit -token ... -file test.gpx`  
3. Проверьте данные: `curl http://localhost:8080/api/v1/heatmap/hot-edges`  

---

## 📋 Технологии

| Слой | Технология | Язык |
|------|------------|------|
| **Web Server** | Gin 1.9.1 | Go |
| **Database** | PostgreSQL 16 | SQL |
| **Spatial** | PostGIS 3.4 | SQL |
| **Routing** | pgRouting | SQL |
| **Cache** | Redis 7 | - |
| **Frontend** | React 18 | TypeScript |
| **Map** | MapLibre GL JS | JavaScript |
| **Build** | Vite 5.4 | Node.js |

**Бэкенд: 100% Go ✅ | Фронтенд: React + TypeScript ✅**  

---

## 🔍 Качество кода

- **Архитектура:** Чистая архитектура (Handler → Service → Repository → Database)  
- **Type Safety:** Строгие типы в Go + TypeScript  
- **Error Handling:** Sentinel-ошибки, правильная передача ошибок  
- **Testing:** Unit-тесты с моками, интеграционные тесты с Docker  
- **Security:** Предотвращение IDOR, SQL-инъекций, хэширование паролей  

---

## 📚 Полная документация

См. **[DOCUMENTATION.md](./DOCUMENTATION.md)** для:  
- Полного руководства по архитектуре с диаграммами  
- Объяснения алгоритмов (маршрутизация, привязка к карте, heatmap)  
- Исправлений безопасности и заметок код-ревью  
- Полного справочника API с примерами  
- Руководства по настройке разработки  
- Бенчмарков производительности  

---

## 🎯 Следующие шаги

1. Полировка документации  
2. Тюнинг производительности / кэширование  
3. Продакшен-деплой  

---

**Версия:** Фаза 4 (реальный OSM) (2026-02-12)  
**Бэкенд:** 100% Go ✅  
**Статус:** готово к продакшен-«закалке»