package text_chunk

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/google/uuid"
)

type ContentSourceType string

const (
	ContentSourceTypeGame      ContentSourceType = "game"
	ContentSourceTypeArticle   ContentSourceType = "article"
	ContentSourceTypeSubtitles ContentSourceType = "subtitles"
	ContentSourceTypeDialogue  ContentSourceType = "dialogue"
	ContentSourceTypeOther     ContentSourceType = "other"
)

type ContentSource struct {
	ID        uuid.UUID         `json:"id,omitempty"`
	Name      string            `json:"name,omitempty"`
	Type      ContentSourceType `json:"type,omitempty"`
	Language  string            `json:"language,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
}

type TextChunk struct {
	ID          uuid.UUID `json:"id,omitempty"`
	SourceID    uuid.UUID `json:"source_id,omitempty"`
	Text        string    `json:"text,omitempty"`
	Speaker     string    `json:"speaker,omitempty"`
	Scene       string    `json:"scene,omitempty"`
	Topic       string    `json:"topic,omitempty"`
	Level       string    `json:"level,omitempty"`
	Order       int       `json:"order"`
	ContentHash string    `json:"content_hash,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

func NewContentSource(name string, sourceType ContentSourceType, language string) ContentSource {
	return ContentSource{
		ID:        uuid.New(),
		Name:      name,
		Type:      sourceType,
		Language:  language,
		CreatedAt: time.Now().UTC(),
	}
}

func New(sourceID uuid.UUID, text, speaker, scene, topic, level string, order int) TextChunk {
	normalized := NormalizeText(text)

	return TextChunk{
		ID:          uuid.New(),
		SourceID:    sourceID,
		Text:        normalized,
		Speaker:     strings.TrimSpace(speaker),
		Scene:       strings.TrimSpace(scene),
		Topic:       strings.TrimSpace(topic),
		Level:       strings.TrimSpace(level),
		Order:       order,
		ContentHash: Hash(sourceID, normalized),
		CreatedAt:   time.Now().UTC(),
	}
}

func NormalizeText(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func Hash(sourceID uuid.UUID, normalizedText string) string {
	sum := sha256.Sum256([]byte(sourceID.String() + ":" + normalizedText))
	return hex.EncodeToString(sum[:])
}
