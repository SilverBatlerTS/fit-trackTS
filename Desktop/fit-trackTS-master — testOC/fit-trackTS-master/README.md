# FitTrack — интеллектуальный трекинг активностей и глобальная тепловая карта

> **Краткое описание:** FitTrack — геопространственная фитнес-платформа с умной маршрутизацией, глобальной тепловой картой и статистикой в реальном времени. Backend на Go 1.22 + Gin, Frontend на React + TypeScript, БД PostgreSQL 16 + PostGIS 3.4 + pgRouting 4.0.x.

**Масштабируемая геопространственная фитнес-платформа: умная маршрутизация, глобальная тепловая карта активностей и статистика в реальном времени.**

🚀 **Статус:** Production-ready | Маршрутизация ✅ | Загрузка активностей ✅ | Docker ✅  
📊 **Покрытие тестами:** geospatial 91.7% | jwt 90.5% | parser 61.7% | service 37.2%  
🏗️ **Архитектура:** Go-бэкенд + React-фронтенд

---

## 📖 Быстрая навигация

- **[Быстрый старт](#быстрый-старт)** — запустить за 5 минут  
- **[Архитектура](#архитектура)** — дизайн системы и стек  
- **[Возможности](#-возможности)** — что реализовано  
- **[Тестирование](#-тестирование)** — запуск тестов  
- **[Документация](#-документация)** — подробные описания  

---

## 🚀 Быстрый старт

### Требования
- **Docker и Docker Compose** (для полного стека)  
- **Go 1.22+** (разработка бэкенда)  
- **Node.js 18+** (разработка фронтенда)  

### Запуск через Docker
```bash
# 1. Запуск сервисов (PostgreSQL + Redis)
docker compose up -d postgres redis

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

### Импорт OSM данных (Берлин)
```powershell
docker compose --profile tools run --rm osm2pgsql -c "osm2pgsql --create --slim --hstore --cache 2000 --database fittrack --username fittrack --host postgres --port 5432 /data/berlin-latest.osm.pbf"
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

✅ **Smart Routing** — pgRouting с мультикритериями (road_bike, mtb, safety)  
✅ **Activity Upload** — Парсинг GPX/FIT/TCX (асинхронный, неблокирующий)  
✅ **Global Heatmap** — Плотность в реальном времени с MVT-тайлами + кэширование Redis  
✅ **Map Matching** — Привязка GPS-трека к дорожной сети  
✅ **Authentication** — JWT-токены + хэширование паролей bcrypt  
✅ **Statistics** — Топ-10 улиц в сайдбаре (автообновление каждые 5 сек)  
✅ **Clean Architecture** — Handlers → Services → Repositories → Database  

---

## 📂 Структура проекта

```
├── backend/
│   ├── cmd/
│   │   ├── api/              # Точка входа HTTP-сервера
│   │   ├── debug-fit/        # Отладчик формата FIT
│   │   └── upload-fit-cli/   # CLI-инструмент для загрузки файлов
│   ├── internal/
│   │   ├── handler/          # Обработчики HTTP-запросов
│   │   ├── service/          # Бизнес-логика
│   │   ├── repository/       # Слой доступа к данным
│   │   ├── domain/           # Основные типы и интерфейсы
│   │   ├── config/           # Конфигурация окружения
│   │   └── middleware/       # Auth, CORS, Rate Limit
│   ├── pkg/
│   │   ├── parser/           # Парсеры FIT, GPX, TCX
│   │   ├── geospatial/       # Привязка к карте, кодирование MVT
│   │   └── jwt/              # Управление токенами
│   ├── Dockerfile            # Multi-stage сборка (non-root)
│   └── go.mod
├── frontend/                 # React + TypeScript + MapLibre
├── docker-compose.yml        # PostgreSQL + Redis + API
├── Makefile                  # Автоматизация задач
├── run_tests.ps1             # Скрипт тестирования (Windows)
└── .env.test                 # Конфигурация тестов
```

---

## 📊 Тестирование

### Покрытие тестами

| Пакет | Покрытие | Статус |
|-------|----------|--------|
| pkg/geospatial | 91.7% | ✅ |
| pkg/jwt | 90.5% | ✅ |
| pkg/parser | 61.7% | ✅ |
| internal/service | 37.2% | ✅ |
| internal/handler | 26.1% | ✅ |
| internal/repository | 18.8% | ✅ |

### Запуск тестов

**Windows (PowerShell):**
```powershell
# Все тесты с Docker
.\run_tests.ps1

# Только unit-тесты
.\run_tests.ps1 -UnitOnly

# Без запуска Docker (если контейнер уже работает)
.\run_tests.ps1 -SkipDocker
```

**Linux/macOS (Makefile):**
```bash
make test              # Все тесты
make test-unit         # Только unit-тесты
make test-integration  # Интеграционные тесты с локальной БД
make docker-up         # Запустить контейнеры
make docker-down       # Остановить контейнеры
```

**Ручной запуск:**
```bash
cd backend

# Unit-тесты (без Docker)
go test ./pkg/... ./internal/service/... -v -cover

# Интеграционные тесты (с локальной БД)
USE_LOCAL_DB=true go test ./... -v -timeout 120s
```

---

## 🛠️ CLI-инструменты

### CLI для загрузки активности

```bash
cd backend
go build -o upload-fit ./cmd/upload-fit-cli

# Загрузка активности
./upload-fit -token "JWT_TOKEN" -file activity.fit -sport road_bike
```

См. [backend/cmd/upload-fit-cli/README.md](./backend/cmd/upload-fit-cli/README.md) для полного использования.  

### Отладка FIT-парсера

```bash
cd backend
go run ./cmd/debug-fit/main.go activity.fit
```

---

## 📡 API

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

### Маршрутизация
```
POST /api/v1/routing/route             (поиск маршрута)
POST /api/v1/routing/optimize          (оптимизация маршрута)
GET  /api/v1/routing/routes/:id        (получение маршрута)
```

---

## 📋 Технологии

| Слой | Технология | Язык |
|------|------------|------|
| **Web Server** | Gin 1.9.1 | Go |
| **Database** | PostgreSQL 16 | SQL |
| **Spatial** | PostGIS 3.4 | SQL |
| **Routing** | pgRouting 4.0 | SQL |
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
- **Testing:** Unit-тесты с моками, интеграционные тесты с локальной БД  
- **Security:** Предотвращение IDOR, SQL-инъекций, хэширование паролей  
- **Docker:** Multi-stage сборка, non-root пользователь, healthcheck  

---

## 📚 Документация

| Файл | Описание |
|------|----------|
| [DEVELOPMENT.md](./DEVELOPMENT.md) | Архитектура, алгоритмы, стандарты кода |
| [OPERATIONS.md](./OPERATIONS.md) | Docker, импорт OSM, развёртывание |
| [OPEN_C_REPORT.md](./OPEN_C_REPORT.md) | Отчёт о рефакторинге и состоянии проекта |

---

## 🎯 Следующие шаги

1. Повышение покрытия тестов (service, repository)  
2. Тюнинг производительности / кэширование  
3. Продакшен-деплой (Kubernetes, CI/CD)  

---

**Версия:** 2026-04-02  
**Бэкенд:** 100% Go ✅  
**Статус:** Production-ready
