package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Conversation struct {
	ID         uuid.UUID       `json:"id" db:"id"`
	DocumentID uuid.UUID       `json:"document_id" db:"document_id"`
	Question   string          `json:"question" db:"question"`
	Answer     string          `json:"answer" db:"answer"`
	ChunksUsed json.RawMessage `json:"chunks_used" db:"chunks_used"`
	CreatedAt  time.Time       `json:"created_at" db:"created_at"`
}

type ChatRequest struct {
	DocumentID uuid.UUID `json:"document_id" binding:"required"`
	Question   string    `json:"question" binding:"required"`
}

type ChatResponse struct {
	Answer     string      `json:"answer"`
	Sources    []uuid.UUID `json:"sources"`
	Confidence float32     `json:"confidence"`
}

type ConversationHistory struct {
	Conversations []Conversation `json:"conversations"`
	Total         int            `json:"total"`
}
