package handlers

import (
	"context"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"document-analysis-backend/database"
	"document-analysis-backend/models"
	"document-analysis-backend/services"
	"document-analysis-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UploadHandler struct {
	db           *database.DB
	pdfProcessor *services.PDFProcessor
	maxFileSize  int64
}

func NewUploadHandler(db *database.DB, pdfProcessor *services.PDFProcessor, maxFileSizeMB int) *UploadHandler {
	return &UploadHandler{
		db:           db,
		pdfProcessor: pdfProcessor,
		maxFileSize:  int64(maxFileSizeMB) * 1024 * 1024, // Convert MB to bytes
	}
}

func (h *UploadHandler) UploadDocument(c *gin.Context) {
	// Parse multipart form
	if err := c.Request.ParseMultipartForm(h.maxFileSize); err != nil {
		utils.RespondBadRequest(c, fmt.Errorf("failed to parse form: %w", err))
		return
	}

	// Get file from form
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		utils.RespondBadRequest(c, fmt.Errorf("no file uploaded: %w", err))
		return
	}
	defer file.Close()

	// Validate file
	if err := h.validateFile(header); err != nil {
		utils.RespondBadRequest(c, err)
		return
	}

	// Generate unique filename
	documentID := uuid.New()
	filename := fmt.Sprintf("%s_%s", documentID.String(), header.Filename)

	// Create uploads directory if it doesn't exist
	uploadDir := "uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		utils.RespondInternalError(c, fmt.Errorf("failed to create upload directory: %w", err))
		return
	}

	// Save file temporarily
	filePath := filepath.Join(uploadDir, filename)
	if err := h.saveFile(file, filePath); err != nil {
		utils.RespondInternalError(c, fmt.Errorf("failed to save file: %w", err))
		return
	}

	// Get file size
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		os.Remove(filePath) // Clean up on error
		utils.RespondInternalError(c, fmt.Errorf("failed to get file info: %w", err))
		return
	}

	// Store document in database
	document := models.Document{
		ID:           documentID,
		Filename:     filename,
		OriginalName: header.Filename,
		FileSize:     fileInfo.Size(),
		Status:       string(models.StatusProcessing),
		UploadTime:   time.Now(),
	}

	if err := h.storeDocument(c.Request.Context(), &document); err != nil {
		os.Remove(filePath) // Clean up on error
		utils.RespondInternalError(c, fmt.Errorf("failed to store document: %w", err))
		return
	}

	// Start async processing
	go func() {
		ctx := context.Background()
		if err := h.pdfProcessor.ProcessDocument(ctx, filePath, documentID); err != nil {
			log.Printf("Failed to process document %s: %v", documentID, err)
		}
	}()

	// Return response
	response := models.UploadResponse{
		DocumentID: documentID,
		Filename:   header.Filename,
		Status:     string(models.StatusProcessing),
		Message:    "Document uploaded successfully and processing started",
	}

	utils.RespondWithSuccess(c, http.StatusCreated, response, "File uploaded successfully")
}

func (h *UploadHandler) validateFile(header *multipart.FileHeader) error {
	// Check file size
	if header.Size > h.maxFileSize {
		return fmt.Errorf("file size %d bytes exceeds maximum allowed size %d bytes", header.Size, h.maxFileSize)
	}

	// Check file extension
	filename := strings.ToLower(header.Filename)
	if !strings.HasSuffix(filename, ".pdf") {
		return fmt.Errorf("only PDF files are supported")
	}

	// Check MIME type
	if header.Header.Get("Content-Type") != "application/pdf" {
		return fmt.Errorf("invalid content type: expected application/pdf")
	}

	return nil
}

func (h *UploadHandler) saveFile(file io.Reader, filePath string) error {
	dst, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	_, err = io.Copy(dst, file)
	if err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	return nil
}

func (h *UploadHandler) storeDocument(ctx context.Context, document *models.Document) error {
	query := `
		INSERT INTO documents (id, filename, original_name, file_size, content_length, upload_time, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := h.db.Pool.Exec(ctx, query,
		document.ID,
		document.Filename,
		document.OriginalName,
		document.FileSize,
		document.ContentLength,
		document.UploadTime,
		document.Status,
	)

	if err != nil {
		return fmt.Errorf("failed to insert document: %w", err)
	}

	return nil
}

// GetUploadStatus returns the processing status of an uploaded document
func (h *UploadHandler) GetUploadStatus(c *gin.Context) {
	documentIDStr := c.Param("id")
	documentID, err := uuid.Parse(documentIDStr)
	if err != nil {
		utils.RespondBadRequest(c, fmt.Errorf("invalid document ID: %w", err))
		return
	}

	document, err := h.getDocumentByID(c.Request.Context(), documentID)
	if err != nil {
		utils.RespondNotFound(c, "Document")
		return
	}

	utils.RespondWithSuccess(c, http.StatusOK, document, "Document status retrieved")
}

func (h *UploadHandler) getDocumentByID(ctx context.Context, documentID uuid.UUID) (*models.Document, error) {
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
