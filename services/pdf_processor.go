package services

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"document-analysis-backend/database"
	"document-analysis-backend/models"
	"document-analysis-backend/utils"

	"github.com/google/uuid"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type PDFProcessor struct {
	db          *database.DB
	chunker     *utils.TextChunker
	embedding   *EmbeddingService
	vectorStore *VectorStoreService
}

func NewPDFProcessor(db *database.DB, chunkSize, chunkOverlap int, embedding *EmbeddingService, vectorStore *VectorStoreService) *PDFProcessor {
	return &PDFProcessor{
		db:          db,
		chunker:     utils.NewTextChunker(chunkSize, chunkOverlap),
		embedding:   embedding,
		vectorStore: vectorStore,
	}
}

func (p *PDFProcessor) ProcessDocument(ctx context.Context, filePath string, documentID uuid.UUID) error {
	log.Printf("Starting processing for document %s", documentID)

	// Extract text from PDF
	text, err := p.extractTextFromPDF(filePath)
	if err != nil {
		return p.updateDocumentStatus(ctx, documentID, models.StatusFailed)
	}

	// Clean up the uploaded file
	defer func() {
		if removeErr := os.Remove(filePath); removeErr != nil {
			log.Printf("Warning: failed to remove uploaded file %s: %v", filePath, removeErr)
		}
	}()

	// Update document with content length
	if err := p.updateDocumentContentLength(ctx, documentID, len(text)); err != nil {
		log.Printf("Failed to update content length: %v", err)
	}

	// Chunk the text
	chunks := p.chunker.ChunkText(text)
	if len(chunks) == 0 {
		log.Printf("No chunks generated for document %s", documentID)
		return p.updateDocumentStatus(ctx, documentID, models.StatusFailed)
	}

	log.Printf("Generated %d chunks for document %s", len(chunks), documentID)

	// Process chunks in batches to avoid overwhelming the API
	batchSize := 10
	for i := 0; i < len(chunks); i += batchSize {
		end := i + batchSize
		if end > len(chunks) {
			end = len(chunks)
		}

		batch := chunks[i:end]
		if err := p.processChunkBatch(ctx, documentID, batch, i); err != nil {
			log.Printf("Failed to process chunk batch: %v", err)
			return p.updateDocumentStatus(ctx, documentID, models.StatusFailed)
		}
	}

	// Update document status and chunk count
	if err := p.updateDocumentCompletion(ctx, documentID, len(chunks)); err != nil {
		log.Printf("Failed to update document completion: %v", err)
		return err
	}

	log.Printf("Successfully processed document %s with %d chunks", documentID, len(chunks))
	return nil
}

func (p *PDFProcessor) extractTextFromPDF(filePath string) (string, error) {
	// Create a temporary directory for extracted content
	tempDir, err := os.MkdirTemp("", "pdfcpu_extract_*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tempDir) // Clean up

	// Create default configuration
	config := model.NewDefaultConfiguration()

	// Extract content from all pages (nil means all pages)
	err = api.ExtractContentFile(filePath, tempDir, nil, config)
	if err != nil {
		return "", fmt.Errorf("failed to extract content from PDF: %w", err)
	}

	// Read the extracted text files
	var fullText string
	err = filepath.WalkDir(tempDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Only process .txt files
		if d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".txt") {
			return nil
		}

		content, readErr := os.ReadFile(path)
		if readErr != nil {
			log.Printf("Warning: failed to read extracted file %s: %v", path, readErr)
			return nil // Continue processing other files
		}

		fullText += string(content) + "\n\n"
		return nil
	})

	if err != nil {
		return "", fmt.Errorf("failed to read extracted content: %w", err)
	}

	if strings.TrimSpace(fullText) == "" {
		return "", fmt.Errorf("no text could be extracted from PDF")
	}

	return fullText, nil
}

func (p *PDFProcessor) processChunkBatch(ctx context.Context, documentID uuid.UUID, chunks []string, startIndex int) error {
	// Generate embeddings for all chunks in the batch
	embeddings, err := p.embedding.GenerateEmbeddings(ctx, chunks)
	if err != nil {
		return fmt.Errorf("failed to generate embeddings: %w", err)
	}

	// Store chunks in database and vectors in Pinecone
	for i, chunk := range chunks {
		chunkIndex := startIndex + i
		embedding := embeddings[i]

		// Store chunk in database first
		chunkID, err := p.storeChunk(ctx, documentID, chunkIndex, chunk)
		if err != nil {
			return fmt.Errorf("failed to store chunk: %w", err)
		}

		// Store vector in Pinecone
		vectorID := fmt.Sprintf("%s_%d", documentID.String(), chunkIndex)
		metadata := map[string]interface{}{
			"document_id": documentID.String(),
			"chunk_id":    chunkID.String(),
			"chunk_index": chunkIndex,
			"content":     chunk,
		}

		if err := p.vectorStore.UpsertVector(ctx, vectorID, embedding, metadata); err != nil {
			log.Printf("Failed to store vector for chunk %s: %v", chunkID, err)
			// Continue processing other chunks even if one fails
			continue
		}

		// Update chunk with vector ID
		if err := p.updateChunkVectorID(ctx, chunkID, vectorID); err != nil {
			log.Printf("Failed to update chunk vector ID: %v", err)
		}
	}

	return nil
}

func (p *PDFProcessor) storeChunk(ctx context.Context, documentID uuid.UUID, chunkIndex int, content string) (uuid.UUID, error) {
	var chunkID uuid.UUID
	query := `
		INSERT INTO document_chunks (document_id, chunk_index, content)
		VALUES ($1, $2, $3)
		RETURNING id`

	err := p.db.Pool.QueryRow(ctx, query, documentID, chunkIndex, content).Scan(&chunkID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to insert chunk: %w", err)
	}

	return chunkID, nil
}

func (p *PDFProcessor) updateChunkVectorID(ctx context.Context, chunkID uuid.UUID, vectorID string) error {
	query := `UPDATE document_chunks SET vector_id = $1 WHERE id = $2`
	_, err := p.db.Pool.Exec(ctx, query, vectorID, chunkID)
	if err != nil {
		return fmt.Errorf("failed to update chunk vector ID: %w", err)
	}
	return nil
}

func (p *PDFProcessor) updateDocumentContentLength(ctx context.Context, documentID uuid.UUID, contentLength int) error {
	query := `UPDATE documents SET content_length = $1 WHERE id = $2`
	_, err := p.db.Pool.Exec(ctx, query, contentLength, documentID)
	return err
}

func (p *PDFProcessor) updateDocumentCompletion(ctx context.Context, documentID uuid.UUID, chunkCount int) error {
	query := `UPDATE documents SET chunk_count = $1, status = $2 WHERE id = $3`
	_, err := p.db.Pool.Exec(ctx, query, chunkCount, models.StatusReady, documentID)
	if err != nil {
		return fmt.Errorf("failed to update document completion: %w", err)
	}
	return nil
}

func (p *PDFProcessor) updateDocumentStatus(ctx context.Context, documentID uuid.UUID, status models.DocumentStatus) error {
	query := `UPDATE documents SET status = $1 WHERE id = $2`
	_, err := p.db.Pool.Exec(ctx, query, status, documentID)
	if err != nil {
		return fmt.Errorf("failed to update document status: %w", err)
	}
	return nil
}

// GetDocumentChunks retrieves all chunks for a document (used for cleanup)
func (p *PDFProcessor) GetDocumentChunks(ctx context.Context, documentID uuid.UUID) ([]models.DocumentChunk, error) {
	query := `
		SELECT id, document_id, chunk_index, content, vector_id, created_at
		FROM document_chunks
		WHERE document_id = $1
		ORDER BY chunk_index`

	rows, err := p.db.Pool.Query(ctx, query, documentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query chunks: %w", err)
	}
	defer rows.Close()

	var chunks []models.DocumentChunk
	for rows.Next() {
		var chunk models.DocumentChunk
		err := rows.Scan(
			&chunk.ID,
			&chunk.DocumentID,
			&chunk.ChunkIndex,
			&chunk.Content,
			&chunk.VectorID,
			&chunk.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan chunk: %w", err)
		}
		chunks = append(chunks, chunk)
	}

	return chunks, nil
}
