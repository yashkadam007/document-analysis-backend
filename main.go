package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"document-analysis-backend/config"
	"document-analysis-backend/database"
	"document-analysis-backend/handlers"
	"document-analysis-backend/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Validate required configuration
	if err := validateConfig(cfg); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	// Initialize database
	db, err := database.NewConnection(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run database migrations
	ctx := context.Background()
	if err := db.RunMigrations(ctx); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize services
	embeddingService, err := services.NewEmbeddingService(cfg.GeminiAPIKey)
	if err != nil {
		log.Fatalf("Failed to initialize embedding service: %v", err)
	}
	defer embeddingService.Close()

	// Initialize vector store - it will automatically get the index host from Pinecone
	// and create the index if it doesn't exist
	vectorStore, err := services.NewVectorStoreService(cfg.PineconeAPIKey, cfg.PineconeIndexName)
	if err != nil {
		log.Fatalf("Failed to initialize vector store: %v", err)
	}

	llmService, err := services.NewLLMService(cfg.GeminiAPIKey)
	if err != nil {
		log.Fatalf("Failed to initialize LLM service: %v", err)
	}
	defer llmService.Close()

	pdfProcessor := services.NewPDFProcessor(db, cfg.ChunkSize, cfg.ChunkOverlap, embeddingService, vectorStore)

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler(db, vectorStore)
	uploadHandler := handlers.NewUploadHandler(db, pdfProcessor, cfg.MaxFileSizeMB)
	chatHandler := handlers.NewChatHandler(db, embeddingService, vectorStore, llmService)
	documentsHandler := handlers.NewDocumentsHandler(db, vectorStore, pdfProcessor)

	// Set up Gin router
	router := setupRouter(healthHandler, uploadHandler, chatHandler, documentsHandler)

	// Create HTTP server
	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Server shutting down...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func setupRouter(health *handlers.HealthHandler, upload *handlers.UploadHandler, chat *handlers.ChatHandler, docs *handlers.DocumentsHandler) *gin.Engine {
	// Set Gin mode
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// CORS configuration
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = []string{"*"} // Configure this properly for production
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Authorization", "Accept"}
	router.Use(cors.New(corsConfig))

	// Request ID middleware
	router.Use(func(c *gin.Context) {
		c.Header("X-Request-ID", generateRequestID())
		c.Next()
	})

	// Health check endpoints
	router.GET("/health", health.HealthCheck)
	router.GET("/health/readiness", health.ReadinessCheck)
	router.GET("/health/liveness", health.LivenessCheck)

	// API routes
	api := router.Group("/api")
	{
		// Document upload
		api.POST("/upload", upload.UploadDocument)
		api.GET("/upload/:id/status", upload.GetUploadStatus)

		// Document management
		api.GET("/documents", docs.ListDocuments)
		api.GET("/documents/:id", docs.GetDocument)
		api.DELETE("/documents/:id", docs.DeleteDocument)
		api.GET("/documents/:id/summary", docs.GetDocumentSummary)

		// Chat/Q&A
		api.POST("/chat", chat.Chat)
		api.GET("/conversations/:docId", chat.GetConversationHistory)
	}

	// Root endpoint
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service": "Document Intelligence Backend",
			"version": "1.0.0",
			"status":  "running",
		})
	})

	return router
}

func validateConfig(cfg *config.Config) error {
	if cfg.GeminiAPIKey == "" {
		return fmt.Errorf("GEMINI_API_KEY is required")
	}
	if cfg.PineconeAPIKey == "" {
		return fmt.Errorf("PINECONE_API_KEY is required")
	}
	if cfg.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	return nil
}

func generateRequestID() string {
	// Simple request ID generation
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
