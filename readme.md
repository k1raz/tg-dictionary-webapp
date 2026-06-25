# Dictionary TG

Dictionary TG is a personal English vocabulary learning system built around a Telegram bot, a Go REST API, background workers, and a React web interface. The project stores user vocabulary, enriches words with AI-generated learning metadata, indexes vocabulary semantically with embeddings, and generates review and exercise flows.

## Screenshots

<p>
  <img src="assets/main.png" alt="Main screen" width="180">
  <img src="assets/global_voc.png" alt="Global vocabulary screen" width="180">
  <img src="assets/quiz.png" alt="Quiz screen" width="180">
  <img src="assets/correct_answer.png" alt="Correct answer screen" width="180">
  <img src="assets/exam_sett.png" alt="Exam settings screen" width="180">
</p>

## Core Capabilities

- Personal vocabulary storage with translation, explanation, examples, level, topic, and notes.
- Global lexical dictionary reused across users as a canonical source for already enriched words.
- Semantic search over personal and global vocabulary using OpenAI embeddings and pgvector.
- Telegram bot commands for adding words, searching, generating exercises, and scheduling reviews.
- REST API for the web app, including vocabulary CRUD, import, search, exercises, exams, metrics, and review scheduling.
- Background enrichment pipeline that fills missing word metadata through OpenAI and reindexes embeddings.
- Exercise checking with local deterministic validation plus optional LLM grammar and feedback checks.
- Spaced-review scheduling with ease factor, repetition count, review interval, and due reminders.

## Architecture

The backend follows a ports-and-adapters structure:

```text
cmd/*
  -> internal/httpapi, internal/infra/telegram, internal/worker
  -> internal/app/commands and internal/app/exercise
  -> internal/domain
  -> internal/ports
  -> internal/infra/postgres, internal/infra/redis, internal/infra/openai
```

Main responsibilities:

- `internal/domain`: core entities such as `WordEntry`, `LexicalItem`, `Exercise`, `ReviewItem`, `TextChunk`, and grammar/mistake models.
- `internal/ports`: repository, vector index, embedding, enrichment, queue, and checker interfaces.
- `internal/app`: use cases for adding words, searching, generating exercises, reviewing words, ingestion, and answer checking.
- `internal/infra/postgres`: PostgreSQL repositories, migrations, pgvector storage, and vector search implementation.
- `internal/infra/redis`: Redis Stream queue for asynchronous word enrichment jobs.
- `internal/infra/openai`: OpenAI adapters for embeddings, word enrichment, translation, similarity judging, and exercise checking.
- `internal/infra/telegram`: Telegram bot handlers and semantic answer handling.
- `internal/httpapi`: REST API used by the React frontend.
- `frontend`: Telegram-style web application built with React, TypeScript, Vite, and Tailwind CSS.

## Data Flow

### Add word

```text
Telegram bot or REST API
  -> AddWordUseCase
  -> lexical_items lookup
  -> word_entries save
  -> embedding text builder
  -> OpenAI embeddings
  -> pgvector upsert
  -> Redis enrichment job if metadata is incomplete
```

When a word is added, the system first checks the global `lexical_items` table. If metadata already exists, it is reused. If fields are missing, the word is saved immediately and a Redis Stream job is created so the enrichment worker can fill translation, explanation, example, CEFR level, and topic later.

### Search

```text
Query
  -> OpenAI embedding
  -> pgvector cosine search
  -> filters by user/global scope, entity type, level, topic, language
  -> score threshold and deduplication
```

Search supports `user_only`, `global_only`, and `mixed` modes. Mixed search combines the current user's vocabulary with global lexical items.

### Exercise checking

```text
Answer
  -> local tokenizer and word-form normalization
  -> required-word validation
  -> minimum length and keyword-only checks
  -> inappropriate-token check
  -> optional LLM grammar/feedback check
  -> merged result
```

For Telegram sentence exercises, missing required words can be accepted through semantic alternatives. The bot embeds the required word and candidate answer tokens, compares cosine similarity, and accepts alternatives above the configured threshold.

## Technologies

Backend:

- Go `1.25`
- Standard `net/http` router
- `pgx/v5` for PostgreSQL access
- PostgreSQL 16 with `pgvector`
- Redis 7 Streams for background queues
- OpenAI API for embeddings, enrichment, translation, and LLM-based checks
- Telegram Bot API via `github.com/go-telegram-bot-api/telegram-bot-api/v5`
- Docker and Docker Compose

Frontend:

- React 19
- TypeScript 5
- Vite 6
- Tailwind CSS
- Lucide React icons

Infrastructure:

- `pgvector/pgvector:pg16`
- `redis:7-alpine`
- Multi-binary Alpine Docker image for `bot`, `api`, `worker`, `reindex-worker`, `enrichment-worker`, `translation-worker`, and `ingest-json`

## Algorithms and Implementation Details

- Embedding construction: each entity is converted into labeled text fields before embedding, for example `Word`, `Translation`, `Meaning`, `Example`, `Topic`, and `Level`.
- Vector similarity: pgvector cosine distance is used as `1 - (embedding <=> query)`.
- Approximate nearest neighbor index: embeddings are indexed with pgvector HNSW using `vector_cosine_ops`.
- Search thresholds: word search filters low-confidence results with a minimum similarity score.
- Similar-word detection: newly added words are compared against the user's existing word vectors, filtered by score, deduplicated by normalized word text, and optionally confirmed by an LLM similarity judge.
- Answer normalization: English tokens are extracted with a regex and normalized for common inflections such as plural `s/es`, `ies -> y`, `ing`, and `ed`.
- Sentence validation: answers must use required words, meet a minimum word count, avoid keyword-only responses, and pass inappropriate-token checks.
- Semantic alternatives: Telegram sentence answers can use semantically close alternatives; embeddings are compared with cosine similarity and accepted above the alternative threshold.
- Translation similarity: Telegram translation answers can be compared semantically through embedding cosine similarity instead of exact string matching.
- Review scheduling: review items track `ease_factor`, `interval`, `repetitions`, `last_reviewed_at`, and `due_at`; scores such as `easy`, `good`, `hard`, and `again` adjust the next interval.
- Background enrichment: incomplete words are queued in Redis Streams and processed asynchronously, keeping user-facing add-word operations fast.
- Reindexing: source-of-truth entities are periodically converted back into embedding documents and upserted into the rebuildable `embeddings` index.

## Storage Model

The application creates and maintains these main tables:

- `users`
- `word_entries`
- `lexical_items`
- `lexical_translation_outbox`
- `content_sources`
- `text_chunks`
- `exercises`
- `exercise_answer_results`
- `exam_results`
- `review_items`
- `embeddings`
- `embedding_jobs`

`word_entries`, `lexical_items`, and other domain tables are the source of truth. The `embeddings` table is a rebuildable semantic index.

## REST API

Primary endpoints:

```text
GET    /api/health
GET    /api/words
POST   /api/words
PATCH  /api/words/{id}
DELETE /api/words/{id}
POST   /api/import/words
POST   /api/lexical/{id}/like
GET    /api/search?q=...&mode=mixed
POST   /api/exercises/generate
POST   /api/exercises/check
POST   /api/learn-new/generate
POST   /api/learn-new/answer
POST   /api/exams/completed
GET    /api/metrics
GET    /api/reviews/due
POST   /api/reviews/{wordID}/schedule
POST   /api/reviews/{reviewID}/score
```

## Telegram Commands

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

## Running Locally

Start PostgreSQL with pgvector and Redis:

```bash
docker compose up -d postgres redis
```

Required environment variables:

```env
POSTGRES_PASSWORD=dictionary
DATABASE_URL=postgres://dictionary:dictionary@localhost:5432/dictionary?sslmode=disable
REDIS_ADDR=localhost:6379
TELEGRAM_BOT_TOKEN=...
OPENAI_API_KEY=...
OPENAI_BASE_URL=https://api.openai.com/v1
OPENAI_EMBEDDING_MODEL=text-embedding-3-small
OPENAI_CHAT_MODEL=gpt-5.4-mini
OPENAI_FAST_MODEL=gpt-5.4-nano
OPENAI_TRANSLATION_MODEL=gpt-5.4-nano
EMBEDDING_DIMENSIONS=1024
```

Run the Telegram bot:

```bash
go run ./cmd/bot
```

Run the REST API:

```bash
go run ./cmd/api
```

Run the frontend:

```bash
cd frontend
npm install
npm run dev
```

Run the main Docker Compose services:

```bash
docker compose up -d bot api reindex-worker enrichment-worker
```

Optional workers:

```bash
docker compose --profile translation up -d translation-worker
docker compose --profile combined up -d worker
docker compose --profile ingest up ingest-json
```

## Embedding Dimensions

The default embedding size is `1024` because pgvector HNSW indexes have practical dimension limits. If the configured embedding dimension changes after the database has already been initialized, rebuild the semantic index:

```bash
docker compose exec postgres psql -U dictionary -d dictionary -c "DROP TABLE IF EXISTS embeddings;"
```

This does not delete source vocabulary data. It only removes the rebuildable vector index.

## Tests

Run backend tests:

```bash
go test ./...
```

Run frontend build checks:

```bash
cd frontend
npm run build
```
