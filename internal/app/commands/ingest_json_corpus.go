package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/app/services"
	"github.com/k1raz/dictionary-tg/internal/apperrors"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/domain/text_chunk"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

const defaultJSONIngestBatchSize = 64

type IngestJSONCorpusUseCase struct {
	sources  ports.ContentSourceRepository
	chunks   ports.TextChunkRepository
	lexical  ports.LexicalItemRepository
	embedder ports.EmbeddingService
	vector   ports.VectorIndex
}

type IngestJSONCorpusInput struct {
	SourceName string
	SourceType text_chunk.ContentSourceType
	Language   string
	Topic      string
	Level      string
	Reader     io.Reader
	BatchSize  int
}

type IngestJSONCorpusOutput struct {
	Source       text_chunk.ContentSource
	ChunksSaved  int
	WordsSaved   int
	StringsRead  int
	SkippedEmpty int
}

func NewIngestJSONCorpusUseCase(
	sources ports.ContentSourceRepository,
	chunks ports.TextChunkRepository,
	lexical ports.LexicalItemRepository,
	embedder ports.EmbeddingService,
	vector ports.VectorIndex,
) *IngestJSONCorpusUseCase {
	return &IngestJSONCorpusUseCase{
		sources:  sources,
		chunks:   chunks,
		lexical:  lexical,
		embedder: embedder,
		vector:   vector,
	}
}

func (uc *IngestJSONCorpusUseCase) Execute(ctx context.Context, input IngestJSONCorpusInput) (*IngestJSONCorpusOutput, error) {
	if input.Reader == nil {
		return nil, apperrors.ErrJSONCorpusReaderRequired
	}
	if strings.TrimSpace(input.SourceName) == "" {
		return nil, apperrors.ErrSourceNameRequired
	}
	if input.BatchSize <= 0 {
		input.BatchSize = defaultJSONIngestBatchSize
	}
	if input.SourceType == "" {
		input.SourceType = text_chunk.ContentSourceTypeOther
	}
	if input.Language == "" {
		input.Language = "en"
	}

	source := deterministicContentSource(input.SourceName, input.SourceType, input.Language)
	if err := uc.sources.Save(ctx, source); err != nil {
		return nil, err
	}

	output := &IngestJSONCorpusOutput{Source: source}
	batch := make([]text_chunk.TextChunk, 0, input.BatchSize)
	seenWords := make(map[string]lexical.LexicalItem)
	order := 0

	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		if err := uc.chunks.SaveMany(ctx, batch); err != nil {
			return err
		}
		if err := uc.indexChunks(ctx, source, batch); err != nil {
			return err
		}
		output.ChunksSaved += len(batch)
		batch = batch[:0]
		return nil
	}

	err := walkJSONStringValues(input.Reader, func(value string) error {
		output.StringsRead++
		normalized := normalizeCorpusSentence(value)
		if normalized == "" {
			output.SkippedEmpty++
			return nil
		}
		order++
		chunk := text_chunk.New(source.ID, normalized, "", "", input.Topic, input.Level, order)
		chunk.ID = uuid.NewSHA1(uuid.NameSpaceURL, []byte("dictionary-tg:text-chunk:"+chunk.ContentHash))
		batch = append(batch, chunk)
		for _, word := range extractLexicalWords(normalized) {
			if _, ok := seenWords[word]; ok {
				continue
			}
			seenWords[word] = lexical.New(word, "", "", normalized, input.Level, input.Topic, &source.ID)
		}
		if len(batch) >= input.BatchSize {
			return flush()
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := flush(); err != nil {
		return nil, err
	}

	items := sortedLexicalItems(seenWords)
	if err := uc.saveAndIndexLexicalItems(ctx, items, input.BatchSize); err != nil {
		return nil, err
	}
	output.WordsSaved = len(items)
	return output, nil
}

func deterministicContentSource(name string, sourceType text_chunk.ContentSourceType, language string) text_chunk.ContentSource {
	name = strings.TrimSpace(name)
	language = strings.TrimSpace(language)
	key := strings.ToLower(string(sourceType) + ":" + language + ":" + name)
	return text_chunk.ContentSource{
		ID:        uuid.NewSHA1(uuid.NameSpaceURL, []byte("dictionary-tg:content-source:"+key)),
		Name:      name,
		Type:      sourceType,
		Language:  language,
		CreatedAt: time.Now().UTC(),
	}
}

func (uc *IngestJSONCorpusUseCase) indexChunks(ctx context.Context, source text_chunk.ContentSource, chunks []text_chunk.TextChunk) error {
	texts := make([]string, 0, len(chunks))
	for _, chunk := range chunks {
		texts = append(texts, services.BuildTextChunkEmbeddingText(chunk, &source))
	}
	vectors, err := uc.embedder.EmbedTexts(ctx, texts)
	if err != nil {
		return err
	}
	docs := make([]ports.VectorDocument, 0, len(chunks))
	for idx, chunk := range chunks {
		docs = append(docs, ports.VectorDocument{
			ID:         uuid.New(),
			EntityID:   chunk.ID,
			EntityType: services.EntityTypeTextChunk,
			Text:       texts[idx],
			Vector:     vectors[idx],
			Metadata: map[string]string{
				"source":   source.Name,
				"language": source.Language,
				"topic":    chunk.Topic,
				"level":    chunk.Level,
			},
		})
	}
	return upsertVectorDocuments(ctx, uc.vector, docs)
}

func (uc *IngestJSONCorpusUseCase) saveAndIndexLexicalItems(ctx context.Context, items []lexical.LexicalItem, batchSize int) error {
	for start := 0; start < len(items); start += batchSize {
		end := start + batchSize
		if end > len(items) {
			end = len(items)
		}
		batch := items[start:end]
		for idx := range batch {
			saved, err := saveLexicalItem(ctx, uc.lexical, batch[idx])
			if err != nil {
				return err
			}
			batch[idx] = saved
		}
		texts := make([]string, 0, len(batch))
		for _, item := range batch {
			texts = append(texts, services.BuildLexicalItemEmbeddingText(item))
		}
		vectors, err := uc.embedder.EmbedTexts(ctx, texts)
		if err != nil {
			return err
		}
		docs := make([]ports.VectorDocument, 0, len(batch))
		for idx, item := range batch {
			docs = append(docs, ports.VectorDocument{
				ID:         uuid.New(),
				EntityID:   item.ID,
				EntityType: services.EntityTypeLexicalItem,
				Text:       texts[idx],
				Vector:     vectors[idx],
				Metadata:   lexicalVectorMetadata(item),
			})
		}
		if err := upsertVectorDocuments(ctx, uc.vector, docs); err != nil {
			return err
		}
	}
	return nil
}

func walkJSONStringValues(reader io.Reader, yield func(string) error) error {
	decoder := json.NewDecoder(reader)
	token, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("decode json corpus: %w", err)
	}
	return walkJSONToken(decoder, token, yield)
}

func walkJSONToken(decoder *json.Decoder, token json.Token, yield func(string) error) error {
	switch typed := token.(type) {
	case string:
		return yield(typed)
	case json.Delim:
		return walkJSONDelimited(decoder, typed, yield)
	}
	return nil
}

func walkJSONDelimited(decoder *json.Decoder, delimiter json.Delim, yield func(string) error) error {
	switch delimiter {
	case '[':
		for decoder.More() {
			token, err := decoder.Token()
			if err != nil {
				return fmt.Errorf("decode json array item: %w", err)
			}
			if err := walkJSONToken(decoder, token, yield); err != nil {
				return err
			}
		}
	case '{':
		for decoder.More() {
			if _, err := decoder.Token(); err != nil {
				return fmt.Errorf("decode json object key: %w", err)
			}
			token, err := decoder.Token()
			if err != nil {
				return fmt.Errorf("decode json object value: %w", err)
			}
			if err := walkJSONToken(decoder, token, yield); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unexpected json delimiter %q", delimiter)
	}
	if _, err := decoder.Token(); err != nil {
		return fmt.Errorf("decode json closing delimiter: %w", err)
	}
	return nil
}

func normalizeCorpusSentence(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Trim(value, `"'`)
	value = text_chunk.NormalizeText(value)
	if len([]rune(value)) < 3 {
		return ""
	}
	if len(strings.Fields(value)) == 1 && len(value) < 4 {
		return ""
	}
	return value
}

var englishWordPattern = regexp.MustCompile(`[A-Za-z][A-Za-z']*`)

func extractLexicalWords(sentence string) []string {
	matches := englishWordPattern.FindAllString(sentence, -1)
	words := make([]string, 0, len(matches))
	seen := make(map[string]struct{})
	for _, match := range matches {
		word := normalizeLexicalWord(match)
		if word == "" {
			continue
		}
		if _, ok := seen[word]; ok {
			continue
		}
		seen[word] = struct{}{}
		words = append(words, word)
	}
	return words
}

func normalizeLexicalWord(value string) string {
	value = strings.ToLower(strings.Trim(value, "'"))
	value = strings.TrimSuffix(value, "'s")
	value = strings.TrimSuffix(value, "'re")
	value = strings.TrimSuffix(value, "'ve")
	value = strings.TrimSuffix(value, "'ll")
	value = strings.TrimSuffix(value, "'d")
	value = strings.TrimSuffix(value, "n't")
	if len(value) < 3 || isCorpusStopWord(value) {
		return ""
	}
	return value
}

func isCorpusStopWord(value string) bool {
	_, ok := corpusStopWords[value]
	return ok
}

var corpusStopWords = map[string]struct{}{
	"a": {}, "about": {}, "after": {}, "again": {}, "all": {}, "am": {}, "an": {}, "and": {}, "are": {}, "as": {},
	"at": {}, "back": {}, "be": {}, "because": {}, "been": {}, "before": {}, "being": {}, "both": {}, "but": {}, "by": {},
	"can": {}, "could": {}, "did": {}, "do": {}, "does": {}, "done": {}, "for": {}, "from": {}, "get": {}, "got": {},
	"had": {}, "has": {}, "have": {}, "he": {}, "her": {}, "here": {}, "hers": {}, "him": {}, "his": {}, "how": {},
	"i": {}, "if": {}, "in": {}, "into": {}, "is": {}, "it": {}, "its": {}, "just": {}, "let": {}, "like": {},
	"me": {}, "my": {}, "no": {}, "not": {}, "now": {}, "of": {}, "on": {}, "once": {}, "one": {}, "only": {},
	"or": {}, "our": {}, "out": {}, "over": {}, "please": {}, "so": {}, "some": {}, "such": {}, "than": {}, "that": {},
	"the": {}, "their": {}, "them": {}, "then": {}, "there": {}, "these": {}, "they": {}, "this": {}, "those": {}, "to": {},
	"too": {}, "up": {}, "us": {}, "was": {}, "we": {}, "were": {}, "what": {}, "when": {}, "where": {}, "which": {},
	"who": {}, "why": {}, "will": {}, "with": {}, "would": {}, "you": {}, "your": {}, "yourself": {},
}

func sortedLexicalItems(items map[string]lexical.LexicalItem) []lexical.LexicalItem {
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]lexical.LexicalItem, 0, len(keys))
	for _, key := range keys {
		result = append(result, items[key])
	}
	return result
}
