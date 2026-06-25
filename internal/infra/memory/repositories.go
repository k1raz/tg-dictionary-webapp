package memory

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/domain/exercise"
	"github.com/k1raz/dictionary-tg/internal/domain/grammar"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/domain/review"
	"github.com/k1raz/dictionary-tg/internal/domain/text_chunk"
	"github.com/k1raz/dictionary-tg/internal/domain/user_mistake"
	"github.com/k1raz/dictionary-tg/internal/domain/word_entry"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

var ErrNotFound = errors.New("not found")

type Store struct {
	mu sync.RWMutex

	words          map[uuid.UUID]word_entry.WordEntry
	lexicalItems   map[uuid.UUID]lexical.LexicalItem
	mistakes       map[uuid.UUID]user_mistake.UserMistake
	chunks         map[uuid.UUID]text_chunk.TextChunk
	contentSources map[uuid.UUID]text_chunk.ContentSource
	exercises      map[uuid.UUID]exercise.Exercise
	grammar        map[uuid.UUID]grammar.GrammarConcept
	reviewItems    map[uuid.UUID]review.ReviewItem
}

type WordRepository struct{ store *Store }
type LexicalItemRepository struct{ store *Store }
type MistakeRepository struct{ store *Store }
type TextChunkRepository struct{ store *Store }
type ContentSourceRepository struct{ store *Store }
type ExerciseRepository struct{ store *Store }
type GrammarRepository struct{ store *Store }
type ReviewRepository struct{ store *Store }

func NewStore() *Store {
	return &Store{
		words:          make(map[uuid.UUID]word_entry.WordEntry),
		lexicalItems:   make(map[uuid.UUID]lexical.LexicalItem),
		mistakes:       make(map[uuid.UUID]user_mistake.UserMistake),
		chunks:         make(map[uuid.UUID]text_chunk.TextChunk),
		contentSources: make(map[uuid.UUID]text_chunk.ContentSource),
		exercises:      make(map[uuid.UUID]exercise.Exercise),
		grammar:        make(map[uuid.UUID]grammar.GrammarConcept),
		reviewItems:    make(map[uuid.UUID]review.ReviewItem),
	}
}

func NewWordRepository(store *Store) *WordRepository { return &WordRepository{store: store} }
func NewLexicalItemRepository(store *Store) *LexicalItemRepository {
	return &LexicalItemRepository{store: store}
}
func NewMistakeRepository(store *Store) *MistakeRepository { return &MistakeRepository{store: store} }
func NewTextChunkRepository(store *Store) *TextChunkRepository {
	return &TextChunkRepository{store: store}
}
func NewContentSourceRepository(store *Store) *ContentSourceRepository {
	return &ContentSourceRepository{store: store}
}
func NewExerciseRepository(store *Store) *ExerciseRepository {
	return &ExerciseRepository{store: store}
}
func NewGrammarRepository(store *Store) *GrammarRepository { return &GrammarRepository{store: store} }
func NewReviewRepository(store *Store) *ReviewRepository   { return &ReviewRepository{store: store} }

func (r *WordRepository) Save(ctx context.Context, word word_entry.WordEntry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.words[word.ID] = word
	return nil
}

func (r *WordRepository) GetByID(ctx context.Context, id uuid.UUID) (*word_entry.WordEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	word, ok := r.store.words[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &word, nil
}

func (r *WordRepository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	word, ok := r.store.words[id]
	if !ok || word.UserID != userID {
		return ErrNotFound
	}
	delete(r.store.words, id)
	return nil
}

func (r *WordRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]word_entry.WordEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	words := make([]word_entry.WordEntry, 0)
	for _, word := range r.store.words {
		if word.UserID == userID {
			words = append(words, word)
		}
	}
	return words, nil
}

func (r *WordRepository) ListExerciseCandidates(ctx context.Context, userID uuid.UUID, limit int) ([]word_entry.WordEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	words := make([]word_entry.WordEntry, 0, limit)
	for _, word := range r.store.words {
		if word.UserID == userID && strings.TrimSpace(word.Word) != "" {
			words = append(words, word)
			if len(words) >= limit {
				break
			}
		}
	}
	return words, nil
}

func (r *WordRepository) OldestAndNewestByUser(ctx context.Context, userID uuid.UUID) (*word_entry.WordEntry, *word_entry.WordEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	var oldest *word_entry.WordEntry
	var newest *word_entry.WordEntry
	for _, word := range r.store.words {
		if word.UserID != userID {
			continue
		}
		current := word
		if oldest == nil || current.CreatedAt.Before(oldest.CreatedAt) {
			oldest = &current
		}
		if newest == nil || current.CreatedAt.After(newest.CreatedAt) {
			newest = &current
		}
	}
	if oldest == nil || newest == nil {
		return nil, nil, ErrNotFound
	}
	return oldest, newest, nil
}

func (r *LexicalItemRepository) Save(ctx context.Context, item lexical.LexicalItem) error {
	_, err := r.SaveAndGet(ctx, item)
	return err
}

func (r *LexicalItemRepository) SaveAndGet(ctx context.Context, item lexical.LexicalItem) (*lexical.LexicalItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	for id, existing := range r.store.lexicalItems {
		if existing.Text == item.Text {
			if item.Translation == "" {
				item.Translation = existing.Translation
			}
			if item.Explanation == "" {
				item.Explanation = existing.Explanation
			}
			if item.Example == "" {
				item.Example = existing.Example
			}
			if item.Level == "" {
				item.Level = existing.Level
			}
			if item.Topic == "" {
				item.Topic = existing.Topic
			}
			if item.SourceID == nil {
				item.SourceID = existing.SourceID
			}
			item.CreatedAt = existing.CreatedAt
			item.ID = id
			break
		}
	}
	r.store.lexicalItems[item.ID] = item
	saved := item
	return &saved, nil
}

func (r *LexicalItemRepository) GetByID(ctx context.Context, id uuid.UUID) (*lexical.LexicalItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	item, ok := r.store.lexicalItems[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &item, nil
}

func (r *LexicalItemRepository) GetByText(ctx context.Context, text string) (*lexical.LexicalItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	for _, item := range r.store.lexicalItems {
		if item.Text == text {
			return &item, nil
		}
	}
	return nil, ErrNotFound
}

func (r *LexicalItemRepository) OldestAndNewest(ctx context.Context) (*lexical.LexicalItem, *lexical.LexicalItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	var oldest *lexical.LexicalItem
	var newest *lexical.LexicalItem
	for _, item := range r.store.lexicalItems {
		current := item
		if oldest == nil || current.CreatedAt.Before(oldest.CreatedAt) {
			oldest = &current
		}
		if newest == nil || current.CreatedAt.After(newest.CreatedAt) {
			newest = &current
		}
	}
	if oldest == nil || newest == nil {
		return nil, nil, ErrNotFound
	}
	return oldest, newest, nil
}

func (r *LexicalItemRepository) ListExerciseCandidates(ctx context.Context, limit int) ([]lexical.LexicalItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	items := make([]lexical.LexicalItem, 0, limit)
	for _, item := range r.store.lexicalItems {
		if strings.TrimSpace(item.Text) != "" {
			items = append(items, item)
			if len(items) >= limit {
				break
			}
		}
	}
	return items, nil
}

func (r *MistakeRepository) Save(ctx context.Context, mistake user_mistake.UserMistake) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.mistakes[mistake.ID] = mistake
	return nil
}

func (r *MistakeRepository) GetByID(ctx context.Context, id uuid.UUID) (*user_mistake.UserMistake, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	mistake, ok := r.store.mistakes[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &mistake, nil
}

func (r *MistakeRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]user_mistake.UserMistake, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	mistakes := make([]user_mistake.UserMistake, 0)
	for _, mistake := range r.store.mistakes {
		if mistake.UserID == userID {
			mistakes = append(mistakes, mistake)
		}
	}
	return mistakes, nil
}

func (r *TextChunkRepository) Save(ctx context.Context, chunk text_chunk.TextChunk) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.chunks[chunk.ID] = chunk
	return nil
}

func (r *TextChunkRepository) SaveMany(ctx context.Context, chunks []text_chunk.TextChunk) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	for _, chunk := range chunks {
		r.store.chunks[chunk.ID] = chunk
	}
	return nil
}

func (r *TextChunkRepository) GetByID(ctx context.Context, id uuid.UUID) (*text_chunk.TextChunk, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	chunk, ok := r.store.chunks[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &chunk, nil
}

func (r *TextChunkRepository) ListBySource(ctx context.Context, sourceID uuid.UUID) ([]text_chunk.TextChunk, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	chunks := make([]text_chunk.TextChunk, 0)
	for _, chunk := range r.store.chunks {
		if chunk.SourceID == sourceID {
			chunks = append(chunks, chunk)
		}
	}
	return chunks, nil
}

func (r *TextChunkRepository) ListExerciseCandidates(ctx context.Context, limit int) ([]text_chunk.TextChunk, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}

	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	chunks := make([]text_chunk.TextChunk, 0, len(r.store.chunks))
	for _, chunk := range r.store.chunks {
		if strings.TrimSpace(chunk.Text) == "" {
			continue
		}
		chunks = append(chunks, chunk)
	}
	sort.Slice(chunks, func(i, j int) bool {
		if chunks[i].CreatedAt.Equal(chunks[j].CreatedAt) {
			return chunks[i].Order > chunks[j].Order
		}
		return chunks[i].CreatedAt.After(chunks[j].CreatedAt)
	})
	if len(chunks) > limit {
		chunks = chunks[:limit]
	}
	return chunks, nil
}

func (r *ContentSourceRepository) Save(ctx context.Context, source text_chunk.ContentSource) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.contentSources[source.ID] = source
	return nil
}

func (r *ContentSourceRepository) GetByID(ctx context.Context, id uuid.UUID) (*text_chunk.ContentSource, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	source, ok := r.store.contentSources[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &source, nil
}

func (r *ExerciseRepository) Save(ctx context.Context, ex exercise.Exercise) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.exercises[ex.ID] = ex
	return nil
}

func (r *ExerciseRepository) GetByID(ctx context.Context, id uuid.UUID) (*exercise.Exercise, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	ex, ok := r.store.exercises[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &ex, nil
}

func (r *ExerciseRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]exercise.Exercise, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	exercises := make([]exercise.Exercise, 0, len(r.store.exercises))
	for _, ex := range r.store.exercises {
		exercises = append(exercises, ex)
	}
	return exercises, nil
}

func (r *GrammarRepository) Save(ctx context.Context, concept grammar.GrammarConcept) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.grammar[concept.ID] = concept
	return nil
}

func (r *GrammarRepository) GetByID(ctx context.Context, id uuid.UUID) (*grammar.GrammarConcept, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	concept, ok := r.store.grammar[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &concept, nil
}

func (r *ReviewRepository) Save(ctx context.Context, item review.ReviewItem) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	for id, existing := range r.store.reviewItems {
		if existing.UserID == item.UserID && existing.EntityType == item.EntityType && existing.EntityID == item.EntityID {
			item.ID = id
			break
		}
	}
	r.store.reviewItems[item.ID] = item
	return nil
}

func (r *ReviewRepository) GetDue(ctx context.Context, userID uuid.UUID, limit int) ([]review.ReviewItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	items := make([]review.ReviewItem, 0)
	now := time.Now().UTC()
	for _, item := range r.store.reviewItems {
		if item.UserID == userID && !item.DueAt.After(now) {
			items = append(items, item)
			if limit > 0 && len(items) >= limit {
				break
			}
		}
	}
	return items, nil
}

func (r *ReviewRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]review.ReviewItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	items := make([]review.ReviewItem, 0)
	for _, item := range r.store.reviewItems {
		if item.UserID == userID {
			items = append(items, item)
		}
	}
	return items, nil
}

func (r *ReviewRepository) GetByIDForUser(ctx context.Context, userID, id uuid.UUID) (*review.ReviewItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	item, ok := r.store.reviewItems[id]
	if !ok || item.UserID != userID {
		return nil, ErrNotFound
	}
	return &item, nil
}

func (r *ReviewRepository) ListDueReminderUsers(ctx context.Context, limit int) ([]ports.DueReviewReminder, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 100
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()

	now := time.Now().UTC()
	counts := make(map[uuid.UUID]int)
	hasUnsent := make(map[uuid.UUID]bool)
	for _, item := range r.store.reviewItems {
		if item.EntityType != "word_entry" || item.DueAt.After(now) {
			continue
		}
		counts[item.UserID]++
		if item.ReminderSentAt == nil {
			hasUnsent[item.UserID] = true
		}
	}

	reminders := make([]ports.DueReviewReminder, 0, len(counts))
	for userID, count := range counts {
		if !hasUnsent[userID] {
			continue
		}
		reminders = append(reminders, ports.DueReviewReminder{UserID: userID, DueCount: count})
		if len(reminders) >= limit {
			break
		}
	}
	return reminders, nil
}

func (r *ReviewRepository) MarkDueRemindersSent(ctx context.Context, userID uuid.UUID, sentAt time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if sentAt.IsZero() {
		sentAt = time.Now().UTC()
	}
	sentAt = sentAt.UTC()
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	for id, item := range r.store.reviewItems {
		if item.UserID != userID || item.EntityType != "word_entry" || item.DueAt.After(sentAt) || item.ReminderSentAt != nil {
			continue
		}
		item.ReminderSentAt = &sentAt
		r.store.reviewItems[id] = item
	}
	return nil
}
