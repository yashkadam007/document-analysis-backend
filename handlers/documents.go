package handlers

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"document-analysis-backend/database"
	"document-analysis-backend/models"
	"document-analysis-backend/services"
	"document-analysis-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DocumentsHandler struct {
	db           *database.DB
	vectorStore  *services.VectorStoreService
	pdfProcessor *services.PDFProcessor
}

func NewDocumentsHandler(db *database.DB, vectorStore *services.VectorStoreService, pdfProcessor *services.PDFProcessor) *DocumentsHandler {
	return &DocumentsHandler{
		db:           db,
		vectorStore:  vectorStore,
		pdfProcessor: pdfProcessor,
	}
}

func (h *DocumentsHandler) ListDocuments(c *gin.Context) {
	ctx := c.Request.Context()

	// Parse query parameters for pagination
	page := 1
	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	limit := 20
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	offset := (page - 1) * limit

	// Get total count
	total, err := h.getDocumentCount(ctx)
	if err != nil {
		utils.RespondInternalError(c, fmt.Errorf("failed to get document count: %w", err))
		return
	}

	// Get documents
	documents, err := h.getDocuments(ctx, limit, offset)
	if err != nil {
		utils.RespondInternalError(c, fmt.Errorf("failed to get documents: %w", err))
		return
	}

	response := struct {
		Documents []models.Document `json:"documents"`
		Total     int               `json:"total"`
		Page      int               `json:"page"`
		Limit     int               `json:"limit"`
		Pages     int               `json:"pages"`
	}{
		Documents: documents,
		Total:     total,
		Page:      page,
		Limit:     limit,
		Pages:     (total + limit - 1) / limit, // Calculate total pages
	}

	utils.RespondWithSuccess(c, http.StatusOK, response, "Documents retrieved successfully")
}

func (h *DocumentsHandler) GetDocument(c *gin.Context) {
	documentIDStr := c.Param("id")
	documentID, err := uuid.Parse(documentIDStr)
	if err != nil {
		utils.RespondBadRequest(c, fmt.Errorf("invalid document ID: %w", err))
		return
	}

	ctx := c.Request.Context()

	document, err := h.getDocumentByID(ctx, documentID)
	if err != nil {
		utils.RespondNotFound(c, "Document")
		return
	}

	// Get additional statistics
	stats, err := h.getDocumentStats(ctx, documentID)
	if err != nil {
		log.Printf("Failed to get document stats: %v", err)
		// Continue without stats
	}

	response := struct {
		*models.Document
		Stats map[string]interface{} `json:"stats,omitempty"`
	}{
		Document: document,
		Stats:    stats,
	}

	utils.RespondWithSuccess(c, http.StatusOK, response, "Document retrieved successfully")
}

func (h *DocumentsHandler) DeleteDocument(c *gin.Context) {
	documentIDStr := c.Param("id")
	documentID, err := uuid.Parse(documentIDStr)
	if err != nil {
		utils.RespondBadRequest(c, fmt.Errorf("invalid document ID: %w", err))
		return
	}

	ctx := c.Request.Context()

	// Verify document exists
	document, err := h.getDocumentByID(ctx, documentID)
	if err != nil {
		utils.RespondNotFound(c, "Document")
		return
	}

	// Delete vectors from Pinecone first
	if err := h.vectorStore.DeleteVectorsByDocument(ctx, documentID); err != nil {
		log.Printf("Failed to delete vectors for document %s: %v", documentID, err)
		// Continue with database deletion even if vector deletion fails
	}

	// Delete from database (cascades to chunks and conversations)
	if err := h.deleteDocument(ctx, documentID); err != nil {
		utils.RespondInternalError(c, fmt.Errorf("failed to delete document: %w", err))
		return
	}

	response := struct {
		DocumentID string `json:"document_id"`
		Message    string `json:"message"`
	}{
		DocumentID: documentID.String(),
		Message:    fmt.Sprintf("Document '%s' deleted successfully", document.OriginalName),
	}

	utils.RespondWithSuccess(c, http.StatusOK, response, "Document deleted successfully")
}

func (h *DocumentsHandler) GetDocumentSummary(c *gin.Context) {
	documentIDStr := c.Param("id")
	documentID, err := uuid.Parse(documentIDStr)
	if err != nil {
		utils.RespondBadRequest(c, fmt.Errorf("invalid document ID: %w", err))
		return
	}

	ctx := c.Request.Context()

	// Verify document exists and is ready
	document, err := h.getDocumentByID(ctx, documentID)
	if err != nil {
		utils.RespondNotFound(c, "Document")
		return
	}

	if document.Status != string(models.StatusReady) {
		utils.RespondBadRequest(c, fmt.Errorf("document is not ready for summarization (status: %s)", document.Status))
		return
	}

	// Get document chunks
	chunks, err := h.pdfProcessor.GetDocumentChunks(ctx, documentID)
	if err != nil {
		utils.RespondInternalError(c, fmt.Errorf("failed to get document chunks: %w", err))
		return
	}

	if len(chunks) == 0 {
		utils.RespondBadRequest(c, fmt.Errorf("no content available for summarization"))
		return
	}

	// This would require adding the LLM service to this handler
	// For now, return a placeholder response
	response := struct {
		DocumentID string `json:"document_id"`
		Summary    string `json:"summary"`
		Message    string `json:"message"`
	}{
		DocumentID: documentID.String(),
		Summary:    "Document summary feature not implemented yet. Please use the chat endpoint to ask specific questions about the document.",
		Message:    "Summary feature coming soon",
	}

	utils.RespondWithSuccess(c, http.StatusOK, response, "Summary feature coming soon")
}

func (h *DocumentsHandler) getDocumentCount(ctx context.Context) (int, error) {
	query := `SELECT COUNT(*) FROM documents`
	var count int
	err := h.db.Pool.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count documents: %w", err)
	}
	return count, nil
}

func (h *DocumentsHandler) getDocuments(ctx context.Context, limit, offset int) ([]models.Document, error) {
	query := `
		SELECT id, filename, original_name, file_size, content_length, chunk_count, upload_time, status
		FROM documents
		ORDER BY upload_time DESC
		LIMIT $1 OFFSET $2`

	rows, err := h.db.Pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query documents: %w", err)
	}
	defer rows.Close()

	var documents []models.Document
	for rows.Next() {
		var doc models.Document
		err := rows.Scan(
			&doc.ID,
			&doc.Filename,
			&doc.OriginalName,
			&doc.FileSize,
			&doc.ContentLength,
			&doc.ChunkCount,
			&doc.UploadTime,
			&doc.Status,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan document: %w", err)
		}
		documents = append(documents, doc)
	}

	return documents, nil
}

func (h *DocumentsHandler) getDocumentByID(ctx context.Context, documentID uuid.UUID) (*models.Document, error) {
	query := `
		SELECT id, filename, original_name, file_size, content_length, chunk_count, upload_time, status
		FROM documents
		WHERE id = $1`

	var document models.Document
	err := h.db.Pool.QueryRow(ctx, query, documentID).Scan(
		&document.ID,
		&document.Filename,
		&document.OriginalName,
		&document.FileSize,
		&document.ContentLength,
		&document.ChunkCount,
		&document.UploadTime,
		&document.Status,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get document: %w", err)
	}

	return &document, nil
}

func (h *DocumentsHandler) getDocumentStats(ctx context.Context, documentID uuid.UUID) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Get conversation count
	var conversationCount int
	query := `SELECT COUNT(*) FROM conversations WHERE document_id = $1`
	if err := h.db.Pool.QueryRow(ctx, query, documentID).Scan(&conversationCount); err == nil {
		stats["conversation_count"] = conversationCount
	}

	// Get chunk count with vectors
	var chunksWithVectors int
	query = `SELECT COUNT(*) FROM document_chunks WHERE document_id = $1 AND vector_id IS NOT NULL`
	if err := h.db.Pool.QueryRow(ctx, query, documentID).Scan(&chunksWithVectors); err == nil {
		stats["chunks_with_vectors"] = chunksWithVectors
	}

	// Get last conversation time
	var lastConversation *string
	query = `SELECT created_at FROM conversations WHERE document_id = $1 ORDER BY created_at DESC LIMIT 1`
	err := h.db.Pool.QueryRow(ctx, query, documentID).Scan(&lastConversation)
	if err == nil && lastConversation != nil {
		stats["last_conversation"] = *lastConversation
	}

	return stats, nil
}

func (h *DocumentsHandler) deleteDocument(ctx context.Context, documentID uuid.UUID) error {
	// The database foreign key constraints will handle cascading deletes
	query := `DELETE FROM documents WHERE id = $1`
	_, err := h.db.Pool.Exec(ctx, query, documentID)
	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}
	return nil
}
