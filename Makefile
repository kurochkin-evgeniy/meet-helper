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

# PostgreSQL в Docker + сборка + meet-server в фоне.
# Свежий контейнер при initdb на секунду принимает соединения и тут же
# перезапускается — ждём несколько успешных pg_isready подряд.
start: build
	docker start meet-pg >/dev/null 2>&1 || docker run -d --name meet-pg -p 5432:5432 -e POSTGRES_USER=kevi -e POSTGRES_PASSWORD=kevi -e POSTGRES_DB=meet_helper postgres:16-alpine
	@echo "ожидание PostgreSQL..."
	@n=0; ready=0; \
	while [ $$n -lt 60 ]; do \
		if docker exec meet-pg pg_isready -U kevi -d meet_helper >/dev/null 2>&1; then \
			ready=$$((ready+1)); \
			if [ $$ready -ge 3 ]; then break; fi; \
		else \
			ready=0; \
		fi; \
		n=$$((n+1)); \
		sleep 0.5; \
	done; \
	if [ $$ready -lt 3 ]; then echo "PostgreSQL не поднялся, см. docker logs meet-pg" >&2; exit 1; fi
	MEET_DATABASE_URL="postgres://kevi:kevi@localhost:5432/meet_helper?sslmode=disable" \
	MEET_LLM_PROVIDER="gigachat" \
	nohup ./bin/meet-server >bin/meet-server.log 2>&1 & echo $$! >bin/.meet-server.pid
	@sleep 0.4; \
	if ! kill -0 "$$(cat bin/.meet-server.pid)" 2>/dev/null; then \
		echo "meet-server не стартовал:" >&2; \
		cat bin/meet-server.log >&2; \
		exit 1; \
	fi
	@echo "meet-server запущен (лог: bin/meet-server.log)"

stop:
	@[ -f bin/.meet-server.pid ] && kill "$$(cat bin/.meet-server.pid)" 2>/dev/null || true
	@rm -f bin/.meet-server.pid
	@docker rm -f meet-pg >/dev/null 2>&1 || true
	@echo "всё остановлено"
