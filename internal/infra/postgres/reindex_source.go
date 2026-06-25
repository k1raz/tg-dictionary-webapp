package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/domain/word_entry"
)

type ReindexSource struct {
	pool *pgxpool.Pool
}

func NewReindexSource(pool *pgxpool.Pool) *ReindexSource {
	return &ReindexSource{pool: pool}
}

func (s *ReindexSource) ListWordEntries(ctx context.Context, limit int) ([]word_entry.WordEntry, error) {
	if limit <= 0 {
		limit = 500
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, user_id, word, translation, explanation, example, user_note, level, topic, created_at, updated_at
		FROM word_entries
		ORDER BY updated_at ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list word entries for reindex: %w", err)
	}
	defer rows.Close()

	words := make([]word_entry.WordEntry, 0, limit)
	for rows.Next() {
		word, err := scanWord(rows)
		if err != nil {
			return nil, fmt.Errorf("scan word entry for reindex: %w", err)
		}
		words = append(words, *word)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate word entries for reindex: %w", err)
	}
	return words, nil
}

func (s *ReindexSource) ListWordEntriesNeedingEmbedding(ctx context.Context, model string, limit int) ([]word_entry.WordEntry, error) {
	if limit <= 0 {
		limit = 500
	}

	rows, err := s.pool.Query(ctx, `
		SELECT w.id, w.user_id, w.word, w.translation, w.explanation, w.example, w.user_note, w.level, w.topic, w.created_at, w.updated_at
		FROM word_entries w
		LEFT JOIN embeddings e
			ON e.entity_type = 'word_entry'
			AND e.entity_id = w.id
			AND e.model = $2
		WHERE e.id IS NULL
			OR e.text IS DISTINCT FROM concat_ws(E'\n',
				CASE WHEN btrim(w.word) = '' THEN NULL ELSE 'Word: ' || btrim(w.word) END,
				CASE WHEN btrim(w.translation) = '' THEN NULL ELSE 'Translation: ' || btrim(w.translation) END,
				CASE WHEN btrim(w.explanation) = '' THEN NULL ELSE 'Meaning: ' || btrim(w.explanation) END,
				CASE WHEN btrim(w.example) = '' THEN NULL ELSE 'Example: ' || btrim(w.example) END,
				CASE WHEN btrim(w.user_note) = '' THEN NULL ELSE 'User note: ' || btrim(w.user_note) END,
				CASE WHEN btrim(w.topic) = '' THEN NULL ELSE 'Topic: ' || btrim(w.topic) END,
				CASE WHEN btrim(w.level) = '' THEN NULL ELSE 'Level: ' || btrim(w.level) END
			)
		ORDER BY w.updated_at ASC
		LIMIT $1
	`, limit, model)
	if err != nil {
		return nil, fmt.Errorf("list word entries needing embedding: %w", err)
	}
	defer rows.Close()

	words := make([]word_entry.WordEntry, 0, limit)
	for rows.Next() {
		word, err := scanWord(rows)
		if err != nil {
			return nil, fmt.Errorf("scan word entry needing embedding: %w", err)
		}
		words = append(words, *word)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate word entries needing embedding: %w", err)
	}
	return words, nil
}

func (s *ReindexSource) ListLexicalItems(ctx context.Context, limit int) ([]lexical.LexicalItem, error) {
	if limit <= 0 {
		limit = 500
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, text, translation, explanation, example, level, topic, source_id, created_at
		FROM lexical_items
		ORDER BY created_at ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list lexical items for reindex: %w", err)
	}
	defer rows.Close()

	items := make([]lexical.LexicalItem, 0, limit)
	for rows.Next() {
		item, err := scanLexicalItem(rows)
		if err != nil {
			return nil, fmt.Errorf("scan lexical item for reindex: %w", err)
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate lexical items for reindex: %w", err)
	}
	return items, nil
}

func (s *ReindexSource) ListLexicalItemsNeedingEmbedding(ctx context.Context, model string, limit int) ([]lexical.LexicalItem, error) {
	if limit <= 0 {
		limit = 500
	}

	rows, err := s.pool.Query(ctx, `
		SELECT l.id, l.text, l.translation, l.explanation, l.example, l.level, l.topic, l.source_id, l.created_at
		FROM lexical_items l
		LEFT JOIN embeddings e
			ON e.entity_type = 'lexical_item'
			AND e.entity_id = l.id
			AND e.model = $2
		WHERE e.id IS NULL
			OR e.text IS DISTINCT FROM concat_ws(E'\n',
				CASE WHEN btrim(l.text) = '' THEN NULL ELSE 'Text: ' || btrim(l.text) END,
				CASE WHEN btrim(l.translation) = '' THEN NULL ELSE 'Translation: ' || btrim(l.translation) END,
				CASE WHEN btrim(l.explanation) = '' THEN NULL ELSE 'Meaning: ' || btrim(l.explanation) END,
				CASE WHEN btrim(l.example) = '' THEN NULL ELSE 'Example: ' || btrim(l.example) END,
				CASE WHEN btrim(l.topic) = '' THEN NULL ELSE 'Topic: ' || btrim(l.topic) END,
				CASE WHEN btrim(l.level) = '' THEN NULL ELSE 'Level: ' || btrim(l.level) END
			)
		ORDER BY l.created_at ASC
		LIMIT $1
	`, limit, model)
	if err != nil {
		return nil, fmt.Errorf("list lexical items needing embedding: %w", err)
	}
	defer rows.Close()

	items := make([]lexical.LexicalItem, 0, limit)
	for rows.Next() {
		item, err := scanLexicalItem(rows)
		if err != nil {
			return nil, fmt.Errorf("scan lexical item needing embedding: %w", err)
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate lexical items needing embedding: %w", err)
	}
	return items, nil
}

func (s *ReindexSource) ListLexicalItemsNeedingEnrichment(ctx context.Context, limit int) ([]lexical.LexicalItem, error) {
	if limit <= 0 {
		limit = 500
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, text, translation, explanation, example, level, topic, source_id, created_at
		FROM lexical_items
		WHERE translation = ''
			OR explanation = ''
			OR example = ''
			OR level = ''
			OR topic = ''
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list lexical items needing enrichment: %w", err)
	}
	defer rows.Close()

	items := make([]lexical.LexicalItem, 0, limit)
	for rows.Next() {
		item, err := scanLexicalItem(rows)
		if err != nil {
			return nil, fmt.Errorf("scan lexical item needing enrichment: %w", err)
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate lexical items needing enrichment: %w", err)
	}
	return items, nil
}
