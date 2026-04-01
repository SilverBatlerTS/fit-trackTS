# Makefile для FitTrack Backend
# На Windows нужен make (из WSL, Git Bash или Chocolatey: choco install make)

.PHONY: help build test test-unit test-integration docker-up docker-down docker-logs clean

help: ## Показать справку
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Собрать Go бинарник
	cd backend && go build -o fittrack-api ./cmd/api

test: test-unit test-integration ## Запустить все тесты

test-unit: ## Запустить unit-тесты (без Docker)
	cd backend && go test ./pkg/... ./internal/service/... -v -cover

test-integration: docker-up ## Запустить интеграционные тесты (с локальной БД)
	@echo "Ожидание готовности PostgreSQL..."
	@sleep 5
	cd backend && USE_LOCAL_DB=true go test ./... -v -timeout 120s
	@$(MAKE) docker-down

docker-up: ## Запустить Docker контейнеры (PostgreSQL, Redis)
	docker compose up -d postgres redis
	@echo "Ожидание готовности контейнеров..."
	@sleep 10
	@echo "Контейнеры запущены"

docker-down: ## Остановить Docker контейнеры
	docker compose down

docker-logs: ## Показать логи контейнеров
	docker compose logs -f

docker-ps: ## Показать статус контейнеров
	docker compose ps

clean: ## Очистить артефакты сборки
	cd backend && go clean -cache
	rm -f backend/fittrack-api
