.PHONY: build test test-integration migrate-up migrate-down lint race start stop

build:
	go build -o bin/meet-server ./cmd/meet-server
	go build -o bin/meet-cli ./cmd/meet-cli

# Юнит-тесты (с race-детектором)
test:
	go test -race -v ./tests/unit/...

# Интеграционные тесты (нужен Docker: поднимают PostgreSQL в контейнере)
test-integration:
	go test -v -tags=integration ./tests/integration/...

migrate-up:
	go run ./cmd/migrate up

migrate-down:
	go run ./cmd/migrate down

lint:
	go vet ./...

race:
	go test -race ./...

# PostgreSQL в Docker + сборка + meet-server в фоне
start: build
	docker start meet-pg >/dev/null 2>&1 || docker run -d --name meet-pg -p 5432:5432 -e POSTGRES_USER=kevi -e POSTGRES_PASSWORD=kevi -e POSTGRES_DB=meet_helper postgres:16-alpine >/dev/null
	MEET_DATABASE_URL="postgres://kevi:kevi@localhost:5432/meet_helper?sslmode=disable" \
	MEET_LLM_PROVIDER="gigachat" \
	nohup ./bin/meet-server >bin/meet-server.log 2>&1 & echo $$! >bin/.meet-server.pid
	@echo "meet-server запущен (лог: bin/meet-server.log)"

stop:
	@[ -f bin/.meet-server.pid ] && kill "$$(cat bin/.meet-server.pid)" 2>/dev/null || true
	@rm -f bin/.meet-server.pid
	@docker rm -f meet-pg >/dev/null 2>&1 || true
	@echo "всё остановлено"
