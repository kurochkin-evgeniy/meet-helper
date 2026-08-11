# Meet Helper

Backend-сервис для конспектирования встреч: REST API + CLI-клиент.
Загрузка аудио/текстовых файлов, распознавание речи, краткая выжимка через
LLM, полнотекстовый поиск, вопросы по материалам встречи.

## Архитектура

```
meet-cli ──HTTP──▶ meet-server (:8080) ──▶ application/worker ──▶ PostgreSQL
```

- **meet-server** — REST API (`/api/v1`), фоновая обработка файлов, PostgreSQL.
- **meet-cli** — HTTP-клиент к REST API. Любой другой клиент (бот, curl) может
  использовать тот же API.
- **Авторизация** — API-ключи: `POST /api/v1/auth/register` выдаёт ключ,
  дальше заголовок `Authorization: Bearer <key>`.

## Требования

- Go 1.26
- PostgreSQL (локально или в Docker)
- Опционально: API-ключ DeepSeek или GigaChat (для реального LLM)
- Docker (для `make start` и интеграционных тестов)

## Быстрый старт

```bash
# 1. Запустить всё (PostgreSQL в Docker + сборка + сервер в фоне)
make start

# 2. Зарегистрировать пользователя → получить API-ключ
./bin/meet-cli register bob
#   User ID: 1
#   API key: <KEY>

# 3. Пользоваться CLI
./bin/meet-cli --api-key <KEY> load ./meeting.txt
./bin/meet-cli --api-key <KEY> list

# 4. Остановить всё (сервер + контейнер PostgreSQL)
make stop
```

`make start` поднимает PostgreSQL в Docker (если ещё не запущен), собирает
бинарники, запускает `meet-server` в фоне (лог: `bin/meet-server.log`).
`make stop` останавливает сервер и удаляет контейнер БД.

## Конфигурация

Все настройки — переменные окружения с префиксом `MEET_`.

### Минимальный набор (mock-режим, без внешних API)

```bash
export MEET_DATABASE_URL="postgres://kevi:kevi@localhost:5432/meet_helper?sslmode=disable"
export MEET_SPEECH_PROVIDER="mock"
export MEET_LLM_PROVIDER="mock"
export MEET_SERVER_ADDR=":8080"
export MEET_SERVER_URL="http://localhost:8080"
```

Миграции применяются автоматически при старте `meet-server`.

### Серверные опции

| Переменная | Дефолт | Назначение |
|---|---|---|
| `MEET_SERVER_ADDR` | `:8080` | адрес прослушивания |
| `MEET_MAX_UPLOAD_SIZE` | `52428800` (50MB) | лимит загрузки файла |
| `MEET_WORKER_CONCURRENCY` | `3` | число параллельно обрабатываемых файлов |
| `MEET_UPLOAD_DIR` | `./data/uploads` | куда сохраняются загруженные файлы |
| `MEET_LLM_TIMEOUT` | `120s` | таймаут запросов к LLM |
| `MEET_SPEECH_TIMEOUT` | `60s` | таймаут распознавания речи |

### Клиентские опции

| Переменная | Дефолт | Назначение |
|---|---|---|
| `MEET_SERVER_URL` | `http://localhost:8080` | адрес REST API |
| `MEET_API_KEY` | — | API-ключ (можно задать флагом `--api-key`) |
| `MEET_CLI_TIMEOUT` | `30s` | таймаут HTTP-запросов CLI |

### Выбор LLM-провайдера

**Mock (по умолчанию, без внешних API):**
```bash
export MEET_LLM_PROVIDER="mock"
```

**DeepSeek:**
```bash
export MEET_LLM_PROVIDER="deepseek"
export MEET_DEEPSEEK_API_KEY="<ваш ключ>"
export MEET_DEEPSEEK_BASE_URL="https://api.deepseek.com"
export MEET_DEEPSEEK_MODEL="deepseek-chat"
```

**GigaChat (OAuth2 client_id + client_secret):**
```bash
export MEET_LLM_PROVIDER="gigachat"
export MEET_GIGACHAT_CLIENT_ID="<client_id>"
export MEET_GIGACHAT_CLIENT_SECRET="<client_secret>"
export MEET_GIGACHAT_SCOPE="GIGACHAT_API_PERS"
export MEET_GIGACHAT_AUTH_URL="https://ngw.devices.sberbank.ru:9443/api/v2/oauth"
export MEET_GIGACHAT_BASE_URL="https://gigachat.devices.sberbank.ru/api/v1"
export MEET_GIGACHAT_MODEL="GigaChat-Max"
```

## REST API

Префикс `/api/v1`. Все запросы кроме `register` требуют заголовок
`Authorization: Bearer <api_key>`.

```
POST   /api/v1/auth/register          {external_id}       → {api_key, user_id}
POST   /api/v1/meetings               multipart(file)     → 202 {id, status}
GET    /api/v1/meetings               → [{id, file_name, status, created_at, summary?}]
GET    /api/v1/meetings/{id}          → {id, ..., transcription, summary}
GET    /api/v1/meetings/{id}/status   → {id, status, created_at, updated_at, error_message?}
GET    /api/v1/search?q=keyword       → [{id, file_name, status, snippet?}]
POST   /api/v1/meetings/{id}/chat     {question}          → {question, answer}
POST   /api/v1/meetings/{id}/retry    → {id, status}
DELETE /api/v1/meetings/{id}          → 204
```

Загрузка асинхронная: `POST /meetings` возвращает 202 и id сразу, обработка
идёт в фоне. Статус проверяется через `GET /meetings/{id}/status` (CLI сам
поллит до `completed`/`failed`).

Ошибки: `{"error":{"code":"...","message":"..."}}`, коды 400/401/403/404/409/500/503/504.

### Пример через curl

```bash
# Регистрация → ключ
curl -X POST localhost:8080/api/v1/auth/register -d '{"external_id":"bob"}'

# Загрузка файла
curl -X POST localhost:8080/api/v1/meetings \
  -H "Authorization: Bearer <KEY>" \
  -F "file=@meeting.txt"

# Список встреч
curl localhost:8080/api/v1/meetings -H "Authorization: Bearer <KEY>"
```

## CLI

Все команды принимают `--server` (URL API, дефолт из `MEET_SERVER_URL`) и
`--api-key` (дефолт из `MEET_API_KEY`).

```bash
./bin/meet-cli --api-key <KEY> load ./meeting.txt     # загрузить (поллит до completed)
./bin/meet-cli --api-key <KEY> list                   # список встреч
./bin/meet-cli --api-key <KEY> status 1               # статус обработки
./bin/meet-cli --api-key <KEY> get 1                  # полная транскрипция
./bin/meet-cli --api-key <KEY> find "дедлайн"         # поиск
./bin/meet-cli --api-key <KEY> chat 1 "Что решили?"   # вопрос по встрече
./bin/meet-cli --api-key <KEY> retry 1                # повторить упавшую
./bin/meet-cli --api-key <KEY> delete 1               # удалить встречу
```

## Тесты

```bash
# Юнит-тесты (с race-детектором)
go test -race ./tests/unit/...

# Интеграционные тесты (нужен Docker, поднимает PostgreSQL в контейнере)
go test -tags=integration ./tests/integration/...

# Линтер
go vet ./...
```
