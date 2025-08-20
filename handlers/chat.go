package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"document-analysis-backend/database"
	"document-analysis-backend/models"
	"document-analysis-backend/services"
	"document-analysis-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ChatHandler struct {
	db          *database.DB
	embedding   *services.EmbeddingService
	vectorStore *services.VectorStoreService
	llm         *services.LLMService
}

func NewChatHandler(db *database.DB, embedding *services.EmbeddingService, vectorStore *services.VectorStoreService, llm *services.LLMService) *ChatHandler {
	return &ChatHandler{
		db:          db,
		embedding:   embedding,
		vectorStore: vectorStore,
		llm:         llm,
	}
}

func (h *ChatHandler) Chat(c *gin.Context) {
	var req models.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondBadRequest(c, fmt.Errorf("invalid request body: %w", err))
		return
	}

	ctx := c.Request.Context()

	// Verify document exists and is ready
	document, err := h.getDocumentByID(ctx, req.DocumentID)
	if err != nil {
		utils.RespondNotFound(c, "Document")
		return
	}

	if document.Status != string(models.StatusReady) {
		utils.RespondBadRequest(c, fmt.Errorf("document is not ready for queries (status: %s)", document.Status))
		return
	}

	// Generate embedding for the question
	questionEmbedding, err := h.embedding.GenerateSingleEmbedding(ctx, req.Question)
	if err != nil {
		utils.RespondInternalError(c, fmt.Errorf("failed to generate question embedding: %w", err))
		return
	}

	// Search for relevant chunks
	searchResults, err := h.vectorStore.SearchSimilar(ctx, questionEmbedding, req.DocumentID, 5)
	if err != nil {
		utils.RespondInternalError(c, fmt.Errorf("failed to search vectors: %w", err))
		return
	}

	if len(searchResults) == 0 {
		utils.RespondWithSuccess(c, http.StatusOK, models.ChatResponse{
			Answer:     "I couldn't find any relevant information in the document to answer your question.",
			Sources:    []uuid.UUID{},
			Confidence: 0.0,
		}, "No relevant content found")
		return
	}

	// Get chunk details from database
	relevantChunks, err := h.getChunkDetails(ctx, searchResults)
	if err != nil {
		utils.RespondInternalError(c, fmt.Errorf("failed to get chunk details: %w", err))
		return
	}

	// Get conversation history for context
	history, err := h.getConversationHistory(ctx, req.DocumentID, 5)
	if err != nil {
		// Log error but continue without history
		fmt.Printf("Warning: failed to get conversation history: %v\n", err)
		history = []models.Conversation{}
	}

	// Generate answer using LLM
	var answer string
	if len(history) > 0 {
		answer, err = h.llm.GenerateAnswerWithHistory(ctx, req.Question, relevantChunks, history)
	} else {
		answer, err = h.llm.GenerateAnswer(ctx, req.Question, relevantChunks)
	}

	if err != nil {
		utils.RespondInternalError(c, fmt.Errorf("failed to generate answer: %w", err))
		return
	}

	// Calculate confidence based on similarity scores
	confidence := h.calculateConfidence(searchResults)

	// Extract source chunk IDs
	sources := make([]uuid.UUID, len(relevantChunks))
	for i, chunk := range relevantChunks {
		sources[i] = chunk.ID
	}

	// Store conversation
	if err := h.storeConversation(ctx, req.DocumentID, req.Question, answer, sources); err != nil {
		// Log error but don't fail the request
		fmt.Printf("Warning: failed to store conversation: %v\n", err)
	}

	response := models.ChatResponse{
		Answer:     answer,
		Sources:    sources,
		Confidence: confidence,
	}

	utils.RespondWithSuccess(c, http.StatusOK, response, "Answer generated successfully")
}

func (h *ChatHandler) getDocumentByID(ctx context.Context, documentID uuid.UUID) (*models.Document, error) {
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

func (h *ChatHandler) getChunkDetails(ctx context.Context, searchResults []services.SearchResult) ([]models.ChunkWithScore, error) {
	if len(searchResults) == 0 {
		return []models.ChunkWithScore{}, nil
	}

	// Extract chunk IDs from metadata
	chunkIDs := make([]string, 0, len(searchResults))
	scoreMap := make(map[string]float32)

	for _, result := range searchResults {
		if chunkIDInterface, exists := result.Metadata["chunk_id"]; exists {
			if chunkIDStr, ok := chunkIDInterface.(string); ok {
				chunkIDs = append(chunkIDs, chunkIDStr)
				scoreMap[chunkIDStr] = result.Score
			}
		}
	}

	if len(chunkIDs) == 0 {
		return []models.ChunkWithScore{}, nil
	}

	// Build query with IN clause
	query := `
		SELECT id, document_id, chunk_index, content, vector_id, created_at
		FROM document_chunks
		WHERE id = ANY($1)
		ORDER BY chunk_index`

	rows, err := h.db.Pool.Query(ctx, query, chunkIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to query chunk details: %w", err)
	}
	defer rows.Close()

	var chunks []models.ChunkWithScore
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

		chunkWithScore := models.ChunkWithScore{
			DocumentChunk: chunk,
			Score:         scoreMap[chunk.ID.String()],
		}
		chunks = append(chunks, chunkWithScore)
	}

	return chunks, nil
}

func (h *ChatHandler) getConversationHistory(ctx context.Context, documentID uuid.UUID, limit int) ([]models.Conversation, error) {
	query := `
		SELECT id, document_id, question, answer, chunks_used, created_at
		FROM conversations
		WHERE document_id = $1
		ORDER BY created_at DESC
		LIMIT $2`

	rows, err := h.db.Pool.Query(ctx, query, documentID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query conversation history: %w", err)
	}
	defer rows.Close()

	var conversations []models.Conversation
	for rows.Next() {
		var conv models.Conversation
		err := rows.Scan(
			&conv.ID,
			&conv.DocumentID,
			&conv.Question,
			&conv.Answer,
			&conv.ChunksUsed,
			&conv.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan conversation: %w", err)
		}
		conversations = append(conversations, conv)
	}

	// Reverse to get chronological order
	for i, j := 0, len(conversations)-1; i < j; i, j = i+1, j-1 {
		conversations[i], conversations[j] = conversations[j], conversations[i]
	}

	return conversations, nil
}

func (h *ChatHandler) calculateConfidence(results []services.SearchResult) float32 {
	if len(results) == 0 {
		return 0.0
	}

	// Use the highest similarity score as base confidence
	maxScore := results[0].Score

	// Adjust confidence based on the number of relevant results
	confidence := maxScore
	if len(results) > 1 {
		// Slight boost if we have multiple relevant chunks
		confidence = maxScore * 1.05
	}

	// Cap at 1.0
	if confidence > 1.0 {
		confidence = 1.0
	}

	return confidence
}

func (h *ChatHandler) storeConversation(ctx context.Context, documentID uuid.UUID, question, answer string, sources []uuid.UUID) error {
	chunksUsedJSON, err := json.Marshal(sources)
	if err != nil {
		return fmt.Errorf("failed to marshal chunks used: %w", err)
	}

	query := `
		INSERT INTO conversations (document_id, question, answer, chunks_used, created_at)
		VALUES ($1, $2, $3, $4, $5)`

	_, err = h.db.Pool.Exec(ctx, query, documentID, question, answer, chunksUsedJSON, time.Now())
	if err != nil {
		return fmt.Errorf("failed to insert conversation: %w", err)
	}

	return nil
}

// GetConversationHistory returns the conversation history for a document
func (h *ChatHandler) GetConversationHistory(c *gin.Context) {
	documentIDStr := c.Param("docId")
	documentID, err := uuid.Parse(documentIDStr)
	if err != nil {
		utils.RespondBadRequest(c, fmt.Errorf("invalid document ID: %w", err))
		return
	}

	ctx := c.Request.Context()

	// Verify document exists
	_, err = h.getDocumentByID(ctx, documentID)
	if err != nil {
		utils.RespondNotFound(c, "Document")
		return
	}

	// Get conversation history
	conversations, err := h.getConversationHistory(ctx, documentID, 50) // Get more for history view
	if err != nil {
		utils.RespondInternalError(c, fmt.Errorf("failed to get conversation history: %w", err))
		return
	}

	response := models.ConversationHistory{
		Conversations: conversations,
		Total:         len(conversations),
	}

	utils.RespondWithSuccess(c, http.StatusOK, response, "Conversation history retrieved")
}
