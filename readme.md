- Похожие слова
- Синонимы
- Слова из той же темы
- Фразы, которые часто используются рядом
- Группировка слов по темам автоматически
- Умный поиск по своей базе слов
- Генерация упражнений на основе похожих слов
- Поиск “похожих ошибок” пользователя
- Персональный словарь с контекстом
- Рекомендация следующего слова для изучения
- Поиск примеров из реальных материалов


1. WordEntry
    - слово
    - перевод
    - объяснение
    - пример
    - user note

2. UserMistake
    - неправильное предложение
    - исправленное предложение
    - объяснение ошибки

3. Exercise
    - вопрос
    - правильный ответ
    - тема
    - уровень

4. TextChunk
    - кусок статьи / диалога / субтитров
    - уровень
    - тема

MVP 1: Добавление слова
MVP 2: Умный поиск
MVP 3: Повторение слов
MVP 4: Похожие слова
MVP 5: Упражнения по теме


То есть у тебя будет одна база:

users
words
reviews
mistakes
exercises
text_chunks

## Запуск Telegram bot MVP

Нужны:

- Go
- Docker
- Telegram bot token от BotFather
- OpenAI API key
- OpenAI embedding model `text-embedding-3-small`
- OpenAI chat model `gpt-5.4-mini`
- OpenAI fast model `gpt-5.4-nano` для простых классификаций

Поднять Postgres с pgvector и Redis:

```bash
docker compose up -d postgres redis
```

Создать env:

```bash
cp .env.example .env
```

Минимальные OpenAI-настройки:

```env
OPENAI_API_KEY=...
OPENAI_BASE_URL=https://api.openai.com/v1
OPENAI_EMBEDDING_MODEL=text-embedding-3-small
OPENAI_CHAT_MODEL=gpt-5.4-mini
OPENAI_FAST_MODEL=gpt-5.4-nano
EMBEDDING_DIMENSIONS=1024
```

Если база уже запускалась с другой размерностью embeddings, пересоздай semantic index:

```bash
docker compose exec postgres psql -U dictionary -d dictionary -c "DROP TABLE IF EXISTS embeddings;"
```

`word_entries` при этом не удаляются: `embeddings` является пересоздаваемым индексом.

По умолчанию используется `EMBEDDING_DIMENSIONS=1024`, потому что pgvector HNSW index не поддерживает вектора больше 2000 dimensions.

Заполнить `.env`, затем запустить:

```bash
set -a
source .env
set +a
go run ./cmd/bot
```

Или запустить основной набор сервисов через Docker Compose:

```bash
docker compose up -d bot reindex-worker enrichment-worker
```

В Docker Compose приложение собирается из `Dockerfile`, а контейнеры ходят к инфраструктуре по service names: `postgres`, `redis`.
`translation-worker` не входит в обычный запуск, чтобы массовый перевод через OpenAI не стартовал случайно:

```bash
docker compose --profile translation up -d translation-worker
```

Если нужен старый combined worker с control endpoint:

```bash
docker compose --profile combined up -d worker
```

При старте бот сам создаст:

- `users`
- `word_entries`
- `embeddings`
- pgvector extension и индексы

Команды в Telegram:

```text
/start
/add negotiate
/add negotiate | вести переговоры | to discuss terms to reach an agreement | We need to negotiate the contract terms. | business context | B2 | business communication
/search как сказать договориться об условиях
/exercise
/exercise negotiate
/exersize negotiate
/review_word negotiate
```

При `/add` бот автоматически заполнит пустые поля `translation`, `explanation`, `example`, `level` и `topic` через OpenAI chat-модель. Если ты передал поле вручную, оно не перезаписывается.
Перед обращением к OpenAI `/add` сначала смотрит в общую базу `lexical_items`; если слово уже есть там, использует его как canonical source.
Если данных не хватает, `/add` быстро сохраняет слово и кладет задачу дозаполнения в Redis Stream. Worker позже дозаполнит слово через OpenAI и переиндексирует embeddings.

`/exercise` без аргументов берет самое старое и самое новое слово из твоего словаря и просит написать одно английское предложение с ними.
Задание смешивает английскую инструкцию, русский смысл и пары `word - перевод`.
Если вместо целевого слова использовано близкое по смыслу слово, бот сравнит его через embeddings; достаточно близкая альтернатива принимается и автоматически добавляется в словарь.
Такая альтернатива также сохраняется в общую базу `lexical_items`, чтобы следующие пользователи и будущие упражнения могли переиспользовать ее.

`/exercise <query>` и `/exersize <query>` ищут ближайшее слово в твоем словаре и создают простое translation exercise.

`/review_word` ищет ближайшее слово и ставит его на повторение на следующий день.

## Backend workers

Пользователь не управляет общей базой напрямую. Backend workers обрабатывают фоновые задачи:

- `word_entries`
- `lexical_items`
- Redis Stream `word_enrichment_jobs`

Для локальной разработки можно оставить combined worker, который запускает reindex, enrichment и control endpoint в одном процессе:

```bash
go run ./cmd/worker
```

Для более микросервисного запуска те же задачи можно поднять отдельными процессами:

```bash
go run ./cmd/reindex-worker
go run ./cmd/enrichment-worker
go run ./cmd/translation-worker
```

`reindex-worker` переиндексирует source-of-truth таблицы в `embeddings`.
`enrichment-worker` читает Redis Stream `word_enrichment_jobs`, дозаполняет слова через OpenAI и обновляет `lexical_items`.
`translation-worker` переводит `lexical_items` без `translation` через OpenAI и запускается сразу при старте dedicated процесса; `TRANSLATION_ENABLED` нужен только для автозапуска translation loop внутри combined worker.

Настройки:

```env
REINDEX_INTERVAL=10m
REINDEX_LIMIT=500
EMBEDDING_BATCH_SIZE=64
REDIS_ADDR=localhost:6379
WORD_ENRICHMENT_STREAM=word_enrichment_jobs
WORD_ENRICHMENT_GROUP=word_enrichment_workers
WORKER_CONSUMER=worker-1
WORKER_CONTROL_ADDR=127.0.0.1:8081
```

Workers делают `upsert` в `embeddings`, дозаполняют слова из Redis Stream и обновляют global `lexical_items`; обычные таблицы остаются source of truth.

## REST API и веб-морда

REST API запускается отдельным процессом:

```bash
set -a
source .env
set +a
go run ./cmd/api
```

По умолчанию API слушает `127.0.0.1:8080`. Для локальной веб-морды:

```bash
cd frontend
npm install
npm run dev
```

Vite проксирует `/api/*` на `http://127.0.0.1:8080`, поэтому фронтенд ходит в Go API без отдельной настройки. В Docker Compose API можно поднять так:

```bash
docker compose up -d api reindex-worker enrichment-worker
```

Основные REST endpoints:

```text
GET    /api/words
POST   /api/words
PATCH  /api/words/{id}
DELETE /api/words/{id}
POST   /api/import/words
GET    /api/search?q=...&mode=mixed
POST   /api/exercises/generate
POST   /api/exercises/check
GET    /api/metrics
GET    /api/reviews/due
POST   /api/reviews/{wordID}/schedule
POST   /api/reviews/{reviewID}/score
```

`/api/exercises/generate` принимает JSON с настройками экзамена:

```json
{"mode":"translation|make_sentence|audition|mixed","difficulty":"A1|B1|C1","source":"personal|global"}
```

`/api/import/words` принимает multipart form с полями `file` и `topic`. Поддерживаются `.json`, `.txt`, `.csv`; строки можно передавать в формате `word | translation | explanation | example | note | level | topic`.

Если фронтенд открыт внутри Telegram WebApp, он передает `X-Telegram-User-Id`. В обычном браузере используется `API_DEFAULT_TELEGRAM_USER_ID`.

Для массового перевода `lexical_items` без `translation` через OpenAI включи translation loop в combined worker или запусти dedicated `translation-worker`:

```env
TRANSLATION_ENABLED=true
OPENAI_TRANSLATION_MODEL=gpt-5.4-nano
TRANSLATION_WORKERS=4
TRANSLATION_BATCH_SIZE=50
TRANSLATION_POLL_INTERVAL=1m
TRANSLATION_SOURCE_LANG=en
TRANSLATION_TARGET_LANG=ru
```

`TRANSLATION_ENABLED=true` означает автозапуск translation loop при старте combined worker-процесса. Даже если автозапуск выключен, loop можно включать и выключать без рестарта через control endpoint:

```bash
curl -X POST http://127.0.0.1:8081/translation-worker/start
curl http://127.0.0.1:8081/translation-worker/status
curl -X POST http://127.0.0.1:8081/translation-worker/stop
```

`/translation-worker/status` возвращает JSON: running-флаг, время последнего старта/остановки, последнюю ошибку, настройки batch/shards и счетчики переведенных, пропущенных и outbox-элементов.

Каждая goroutine получает свой shard базы. OpenAI rate limits обрабатываются как обычные ошибки запроса: элемент остается в outbox с отложенной повторной попыткой или будет подобран следующим polling-циклом.
После сохранения перевода обычный reindexer переиндексирует изменившийся `lexical_item`.

## JSON corpus ingestion

Для больших JSON-дампов есть отдельный backend entrypoint. Он не связан с Telegram: ты запускаешь его осознанно, когда хочешь пополнить общую базу.

Разово импортировать файл:

```bash
go run ./cmd/ingest-json \
  --file result.json \
  --source "game dump" \
  --type dialogue \
  --language en \
  --topic dialogue \
  --batch 64
```

Запустить как отдельный ingestion worker и просто складывать `.json` файлы в директорию:

```bash
mkdir -p data/ingest

go run ./cmd/ingest-json \
  --dir data/ingest \
  --type dialogue \
  --language en \
  --topic dialogue \
  --batch 64 \
  --poll 10s
```

Docker-вариант ingestion worker:

```bash
mkdir -p data/ingest
docker compose --profile ingest up -d ingest-json
```

После успешной обработки файл переедет в `data/ingest/_processed`; после ошибки - в `data/ingest/_failed`.

Что он делает:

- читает строковые значения из JSON;
- сохраняет каждую нормальную строку как `text_chunks`, чтобы потом использовать реальные предложения в упражнениях;
- вытаскивает отдельные английские слова в `lexical_items`;
- строит embeddings для `text_chunk` и `lexical_item`;
- пишет в обычные таблицы как source of truth, а `embeddings` использует только как semantic index.

Повторный запуск с тем же `--source`, `--type` и `--language` идемпотентен: `content_source` и `text_chunks` получают стабильные идентификаторы/хеши, поэтому один и тот же дамп не должен плодить дубли.

## Logs

Все Telegram-взаимодействия логируются в stdout как structured slog event `telegram interaction`.
Ключевые поля:

- `telegram_user_id`, `username`, `user_id`
- `operation`
- `query`
- `word`
- `translation`
- `result_count`
- `duration_ms`
- `status`
- `error`

Пример:

```text
msg="telegram interaction" status=ok operation=add username=... word=empty translation=пустой duration_ms=42
```

Архитектура потока:

```text
Telegram adapter
-> app/commands AddWord/SearchWords
-> ports WordRepository/EmbeddingService/VectorIndex
-> infra postgres/openai
```

`word_entries` остается source of truth. Таблица `embeddings` является пересоздаваемым semantic index.
