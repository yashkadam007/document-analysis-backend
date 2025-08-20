package handlers

import (
	"context"
	"net/http"
	"time"

	"document-analysis-backend/database"
	"document-analysis-backend/services"
	"document-analysis-backend/utils"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	db          *database.DB
	vectorStore *services.VectorStoreService
}

func NewHealthHandler(db *database.DB, vectorStore *services.VectorStoreService) *HealthHandler {
	return &HealthHandler{
		db:          db,
		vectorStore: vectorStore,
	}
}

type HealthResponse struct {
	Status    string            `json:"status"`
	Timestamp string            `json:"timestamp"`
	Services  map[string]string `json:"services"`
	Version   string            `json:"version"`
}

func (h *HealthHandler) HealthCheck(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	services := make(map[string]string)
	overallStatus := "healthy"

	// Check database
	if err := h.db.HealthCheck(ctx); err != nil {
		services["database"] = "unhealthy: " + err.Error()
		overallStatus = "unhealthy"
	} else {
		services["database"] = "healthy"
	}

	// Check vector store
	if err := h.vectorStore.HealthCheck(ctx); err != nil {
		services["vector_store"] = "unhealthy: " + err.Error()
		overallStatus = "unhealthy"
	} else {
		services["vector_store"] = "healthy"
	}

	response := HealthResponse{
		Status:    overallStatus,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Services:  services,
		Version:   "1.0.0",
	}

	statusCode := http.StatusOK
	if overallStatus == "unhealthy" {
		statusCode = http.StatusServiceUnavailable
	}

	utils.RespondWithSuccess(c, statusCode, response, "Health check completed")
}

func (h *HealthHandler) ReadinessCheck(c *gin.Context) {
	// Simpler check for readiness probe
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.db.HealthCheck(ctx); err != nil {
		utils.RespondWithError(c, http.StatusServiceUnavailable, err, "Database not ready")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "ready",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

func (h *HealthHandler) LivenessCheck(c *gin.Context) {
	// Simple liveness check
	c.JSON(http.StatusOK, gin.H{
		"status":    "alive",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
