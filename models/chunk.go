package models

import (
	"time"

	"github.com/google/uuid"
)

type DocumentChunk struct {
	ID         uuid.UUID `json:"id" db:"id"`
	DocumentID uuid.UUID `json:"document_id" db:"document_id"`
	ChunkIndex int       `json:"chunk_index" db:"chunk_index"`
	Content    string    `json:"content" db:"content"`
	VectorID   *string   `json:"vector_id" db:"vector_id"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type ChunkWithScore struct {
	DocumentChunk
	Score float32 `json:"score"`
}
