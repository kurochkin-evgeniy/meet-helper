# Meet Helper

Backend-сервис для конспектирования встреч: REST API + CLI-клиент.
Загрузка аудио/текстовых файлов, распознавание речи, краткая выжимка через
LLM, полнотекстовый поиск, вопросы по материалам встречи.


## CLI

```bash

make start

./bin/meet-cli register bob

./bin/meet-cli  load ./meeting.txt     # загрузить (поллит до completed)
./bin/meet-cli  aload ./meeting.txt    # загрузить (без ожидания)
./bin/meet-cli  list                   # список встреч
./bin/meet-cli  status 1               # статус обработки
./bin/meet-cli  get 1                  # полная транскрипция
./bin/meet-cli  find "дедлайн"         # поиск
./bin/meet-cli  chat 1 "Что решили?"   # вопрос по встрече
./bin/meet-cli  retry 1                # повторить упавшую
./bin/meet-cli  delete 1               # удалить встречу


# 4. Остановить всё (сервер + контейнер PostgreSQL)
make stop
```


## Конфигурация


```bash
export MEET_DATABASE_URL="postgres://kevi:kevi@localhost:5432/meet_helper?sslmode=disable"
export MEET_SPEECH_PROVIDER="mock"
export MEET_LLM_PROVIDER="mock"
export MEET_SERVER_ADDR=":8080"
export MEET_SERVER_URL="http://localhost:8080"
```

### Серверные опции

| Переменная | Дефолт | Назначение |
|---|---|---|
| `MEET_SERVER_ADDR` | `:8080` | адрес прослушивания |
| `MEET_MAX_UPLOAD_SIZE` | `52428800` (50MB) | лимит загрузки файла |
| `MEET_WORKER_CONCURRENCY` | `3` | число параллельно обрабатываемых файлов |
| `MEET_UPLOAD_DIR` | `./data/uploads` | куда сохраняются загруженные файлы |
| `MEET_LLM_TIMEOUT` | `120s` | таймаут запросов к LLM |
| `MEET_SPEECH_TIMEOUT` | `10m` | таймаут распознавания речи |

### Клиентские опции

| Переменная | Дефолт | Назначение |
|---|---|---|
| `MEET_SERVER_URL` | `http://localhost:8080` | адрес REST API |
| `MEET_API_KEY` | — | API-ключ (можно задать флагом `--api-key`) |
| `MEET_CLI_TIMEOUT` | `30s` | таймаут HTTP-запросов CLI |

### Выбор speech-провайдера

**Mock (по умолчанию, без внешних API):**
```bash
export MEET_SPEECH_PROVIDER="mock"
```
Для `.txt` читает содержимое файла; для аудио — sidecar `.txt` или заглушку.

**Speechmatics (Batch STT для аудио/видео):**
```bash
export MEET_SPEECH_PROVIDER="speechmatics"
export MEET_SPEECHMATICS_API_KEY="<ваш ключ>"
export MEET_SPEECHMATICS_BASE_URL="https://asr.api.speechmatics.com/v2"
export MEET_SPEECHMATICS_LANGUAGE="ru"
export MEET_SPEECHMATICS_MODEL="enhanced"
# для длинных файлов увеличьте при необходимости:
export MEET_SPEECH_TIMEOUT="10m"
```

Поддерживаемые форматы загрузки: `.txt`, `.mp3`, `.ogg`, `.wav`, `.mp4`, `.m4a`, `.flac`, `.aac`, `.mpeg`.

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
