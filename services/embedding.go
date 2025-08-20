package services

import (
	"context"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type EmbeddingService struct {
	client *genai.Client
}

func NewEmbeddingService(apiKey string) (*EmbeddingService, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	return &EmbeddingService{
		client: client,
	}, nil
}

func (e *EmbeddingService) GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, fmt.Errorf("no texts provided")
	}

	// Process texts individually as Gemini embedding model works with single texts
	var allEmbeddings [][]float32

	for i, text := range texts {
		embedding, err := e.generateSingleEmbeddingWithRetry(ctx, text)
		if err != nil {
			return nil, fmt.Errorf("failed to generate embedding for text %d: %w", i, err)
		}
		allEmbeddings = append(allEmbeddings, embedding)
	}

	return allEmbeddings, nil
}

func (e *EmbeddingService) GenerateSingleEmbedding(ctx context.Context, text string) ([]float32, error) {
	return e.generateSingleEmbeddingWithRetry(ctx, text)
}

func (e *EmbeddingService) generateSingleEmbeddingWithRetry(ctx context.Context, text string) ([]float32, error) {
	var embedding []float32
	var err error

	// Retry logic with exponential backoff
	maxRetries := 3
	baseDelay := time.Second

	for attempt := 0; attempt < maxRetries; attempt++ {
		embedding, err = e.callGeminiEmbedding(ctx, text)
		if err == nil {
			break
		}

		if attempt < maxRetries-1 {
			delay := time.Duration(math.Pow(2, float64(attempt))) * baseDelay
			log.Printf("Gemini embedding API call failed (attempt %d/%d), retrying in %v: %v",
				attempt+1, maxRetries, delay, err)

			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
				continue
			}
		}
	}

	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding after %d attempts: %w", maxRetries, err)
	}

	return embedding, nil
}

func (e *EmbeddingService) callGeminiEmbedding(ctx context.Context, text string) ([]float32, error) {
	// Use Gemini's text-embedding-004 model
	model := e.client.EmbeddingModel("text-embedding-004")

	// Generate embedding for the text
	resp, err := model.EmbedContent(ctx, genai.Text(text))
	if err != nil {
		return nil, fmt.Errorf("Gemini API error: %w", err)
	}

	if resp.Embedding == nil || len(resp.Embedding.Values) == 0 {
		return nil, fmt.Errorf("no embedding returned from Gemini")
	}

	log.Printf("Generated embedding with %d dimensions using Gemini", len(resp.Embedding.Values))
	return resp.Embedding.Values, nil
}

// CosineSimilarity calculates the cosine similarity between two vectors
func (e *EmbeddingService) CosineSimilarity(a, b []float32) float32 {
	if len(a) != len(b) {
		return 0
	}

	var dotProduct, normA, normB float32
	for i := 0; i < len(a); i++ {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (float32(math.Sqrt(float64(normA))) * float32(math.Sqrt(float64(normB))))
}

// Close closes the Gemini client
func (e *EmbeddingService) Close() error {
	return e.client.Close()
}
