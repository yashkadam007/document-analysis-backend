package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port              string
	DatabaseURL       string
	GeminiAPIKey      string
	PineconeAPIKey    string
	PineconeIndexName string
	MaxFileSizeMB     int
	ChunkSize         int
	ChunkOverlap      int
}

func Load() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	maxFileSizeMB, _ := strconv.Atoi(getEnvOrDefault("MAX_FILE_SIZE_MB", "10"))
	chunkSize, _ := strconv.Atoi(getEnvOrDefault("CHUNK_SIZE", "1000"))
	chunkOverlap, _ := strconv.Atoi(getEnvOrDefault("CHUNK_OVERLAP", "200"))

	return &Config{
		Port:              getEnvOrDefault("PORT", "8080"),
		DatabaseURL:       getEnvOrDefault("DATABASE_URL", "postgresql://postgres:[YOUR-PASSWORD]@db.[YOUR-PROJECT-REF].supabase.co:5432/postgres"),
		GeminiAPIKey:      getEnvOrDefault("GEMINI_API_KEY", ""),
		PineconeAPIKey:    getEnvOrDefault("PINECONE_API_KEY", ""),
		PineconeIndexName: getEnvOrDefault("PINECONE_INDEX_NAME", "document-intelligence"),
		MaxFileSizeMB:     maxFileSizeMB,
		ChunkSize:         chunkSize,
		ChunkOverlap:      chunkOverlap,
	}, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
