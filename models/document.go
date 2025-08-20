package models

import (
	"time"

	"github.com/google/uuid"
)

type Document struct {
	ID            uuid.UUID `json:"id" db:"id"`
	Filename      string    `json:"filename" db:"filename"`
	OriginalName  string    `json:"original_name" db:"original_name"`
	FileSize      int64     `json:"file_size" db:"file_size"`
	ContentLength int       `json:"content_length" db:"content_length"`
	ChunkCount    int       `json:"chunk_count" db:"chunk_count"`
	UploadTime    time.Time `json:"upload_time" db:"upload_time"`
	Status        string    `json:"status" db:"status"`
}

type DocumentStatus string

const (
	StatusProcessing DocumentStatus = "processing"
	StatusReady      DocumentStatus = "ready"
	StatusFailed     DocumentStatus = "failed"
)

type UploadResponse struct {
	DocumentID uuid.UUID `json:"document_id"`
	Filename   string    `json:"filename"`
	Status     string    `json:"status"`
	Message    string    `json:"message"`
}

type DocumentListResponse struct {
	Documents []Document `json:"documents"`
	Total     int        `json:"total"`
}
