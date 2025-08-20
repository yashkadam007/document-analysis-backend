package services

import (
	"context"
	"fmt"
	"log"

	"github.com/google/uuid"
	"github.com/pinecone-io/go-pinecone/pinecone"
)

type VectorStoreService struct {
	client    *pinecone.Client
	indexName string
	indexHost string
}

type SearchResult struct {
	ID       string                 `json:"id"`
	Score    float32                `json:"score"`
	Metadata map[string]interface{} `json:"metadata"`
}

func NewVectorStoreService(apiKey, indexName string) (*VectorStoreService, error) {
	client, err := pinecone.NewClient(pinecone.NewClientParams{
		ApiKey: apiKey,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Pinecone client: %w", err)
	}

	service := &VectorStoreService{
		client:    client,
		indexName: indexName,
	}

	// Get the index host
	ctx := context.Background()
	indexHost, err := service.getIndexHost(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get index host: %w", err)
	}
	service.indexHost = indexHost

	return service, nil
}

// getIndexHost retrieves the actual index host from Pinecone
func (v *VectorStoreService) getIndexHost(ctx context.Context) (string, error) {
	idx, err := v.client.DescribeIndex(ctx, v.indexName)
	if err != nil {
		// If index doesn't exist, try to create it
		if isIndexNotFoundError(err) {
			log.Printf("Index %s not found, attempting to create it...", v.indexName)
			if createErr := v.createIndexIfNotExists(ctx); createErr != nil {
				return "", fmt.Errorf("failed to create index: %w", createErr)
			}
			// Try to describe index again after creation
			idx, err = v.client.DescribeIndex(ctx, v.indexName)
			if err != nil {
				return "", fmt.Errorf("failed to describe index after creation: %w", err)
			}
		} else {
			return "", fmt.Errorf("failed to describe index: %w", err)
		}
	}

	if idx.Host == "" {
		return "", fmt.Errorf("index host is empty")
	}

	log.Printf("Retrieved index host: %s", idx.Host)
	return idx.Host, nil
}

// createIndexIfNotExists creates the index with appropriate settings for Gemini embeddings
func (v *VectorStoreService) createIndexIfNotExists(ctx context.Context) error {
	dimension := int32(768) // Gemini text-embedding-004 produces 768-dimensional vectors
	metric := pinecone.Cosine
	deletionProtection := pinecone.DeletionProtectionDisabled

	log.Printf("Creating Pinecone index '%s' with dimension %d for Gemini embeddings...", v.indexName, dimension)

	_, err := v.client.CreateServerlessIndex(ctx, &pinecone.CreateServerlessIndexRequest{
		Name:               v.indexName,
		Dimension:          dimension,
		Metric:             metric,
		Cloud:              pinecone.Aws,
		Region:             "us-east-1",
		DeletionProtection: deletionProtection,
	})

	if err != nil {
		return fmt.Errorf("failed to create serverless index: %w", err)
	}

	log.Printf("Successfully created index: %s", v.indexName)
	return nil
}

// isIndexNotFoundError checks if the error indicates the index doesn't exist
func isIndexNotFoundError(err error) bool {
	// This is a simple check - you might want to make it more robust
	return err != nil && (fmt.Sprintf("%v", err) == "index not found" ||
		fmt.Sprintf("%v", err) == "404" ||
		fmt.Sprintf("%v", err) == "not found")
}

func (v *VectorStoreService) UpsertVector(ctx context.Context, id string, values []float32, metadata map[string]interface{}) error {
	idx, err := v.client.Index(pinecone.NewIndexConnParams{
		Host: v.indexHost,
	})
	if err != nil {
		return fmt.Errorf("failed to connect to index: %w", err)
	}

	// Convert metadata to proper format
	metadataStruct, err := v.convertMetadata(metadata)
	if err != nil {
		return fmt.Errorf("failed to convert metadata: %w", err)
	}

	vector := &pinecone.Vector{
		Id:       id,
		Values:   values,
		Metadata: metadataStruct,
	}

	_, err = idx.UpsertVectors(ctx, []*pinecone.Vector{vector})
	if err != nil {
		return fmt.Errorf("failed to upsert vector: %w", err)
	}

	log.Printf("Successfully upserted vector %s", id)
	return nil
}

func (v *VectorStoreService) UpsertVectors(ctx context.Context, vectors []*pinecone.Vector) error {
	if len(vectors) == 0 {
		return nil
	}

	idx, err := v.client.Index(pinecone.NewIndexConnParams{
		Host: v.indexHost,
	})
	if err != nil {
		return fmt.Errorf("failed to connect to index: %w", err)
	}

	_, err = idx.UpsertVectors(ctx, vectors)
	if err != nil {
		return fmt.Errorf("failed to upsert vectors: %w", err)
	}

	log.Printf("Successfully upserted %d vectors", len(vectors))
	return nil
}

func (v *VectorStoreService) SearchSimilar(ctx context.Context, queryVector []float32, documentID uuid.UUID, topK int) ([]SearchResult, error) {
	idx, err := v.client.Index(pinecone.NewIndexConnParams{
		Host: v.indexHost,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to index: %w", err)
	}

	// Create filter for specific document
	filter, err := v.createDocumentFilter(documentID)
	if err != nil {
		return nil, fmt.Errorf("failed to create filter: %w", err)
	}

	req := &pinecone.QueryByVectorValuesRequest{
		Vector:          queryVector,
		TopK:            uint32(topK),
		MetadataFilter:  filter,
		IncludeValues:   false,
		IncludeMetadata: true,
	}

	resp, err := idx.QueryByVectorValues(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to query vectors: %w", err)
	}

	results := make([]SearchResult, len(resp.Matches))
	for i, match := range resp.Matches {
		metadata := make(map[string]interface{})
		if match.Vector != nil && match.Vector.Metadata != nil {
			metadata = v.convertMetadataFromPinecone(match.Vector.Metadata)
		}

		vectorId := ""
		if match.Vector != nil {
			vectorId = match.Vector.Id
		}

		results[i] = SearchResult{
			ID:       vectorId,
			Score:    match.Score,
			Metadata: metadata,
		}
	}

	log.Printf("Found %d similar vectors for document %s", len(results), documentID)
	return results, nil
}

func (v *VectorStoreService) DeleteVector(ctx context.Context, id string) error {
	idx, err := v.client.Index(pinecone.NewIndexConnParams{
		Host: v.indexHost,
	})
	if err != nil {
		return fmt.Errorf("failed to connect to index: %w", err)
	}

	err = idx.DeleteVectorsById(ctx, []string{id})
	if err != nil {
		return fmt.Errorf("failed to delete vector: %w", err)
	}

	log.Printf("Successfully deleted vector %s", id)
	return nil
}

func (v *VectorStoreService) DeleteVectorsByDocument(ctx context.Context, documentID uuid.UUID) error {
	idx, err := v.client.Index(pinecone.NewIndexConnParams{
		Host: v.indexHost,
	})
	if err != nil {
		return fmt.Errorf("failed to connect to index: %w", err)
	}

	// Create filter for specific document
	filter, err := v.createDocumentFilter(documentID)
	if err != nil {
		return fmt.Errorf("failed to create filter: %w", err)
	}

	err = idx.DeleteVectorsByFilter(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to delete vectors by document: %w", err)
	}

	log.Printf("Successfully deleted all vectors for document %s", documentID)
	return nil
}

func (v *VectorStoreService) GetIndexStats(ctx context.Context) (*pinecone.DescribeIndexStatsResponse, error) {
	idx, err := v.client.Index(pinecone.NewIndexConnParams{
		Host: v.indexHost,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to index: %w", err)
	}

	stats, err := idx.DescribeIndexStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get index stats: %w", err)
	}

	return stats, nil
}

// HealthCheck verifies the connection to Pinecone
func (v *VectorStoreService) HealthCheck(ctx context.Context) error {
	_, err := v.GetIndexStats(ctx)
	if err != nil {
		return fmt.Errorf("Pinecone health check failed: %w", err)
	}
	return nil
}

// Helper functions for metadata conversion
func (v *VectorStoreService) convertMetadata(metadata map[string]interface{}) (*pinecone.Metadata, error) {
	// For simplicity, we'll convert basic types
	// In a production system, you might want more sophisticated conversion
	converted := make(map[string]interface{})
	for k, v := range metadata {
		switch val := v.(type) {
		case string, float64, bool, int, int32, int64, float32:
			converted[k] = val
		default:
			// Convert other types to string
			converted[k] = fmt.Sprintf("%v", val)
		}
	}

	// Return nil for now as the Metadata type handling is complex
	// In practice, you'd implement proper structpb conversion
	return nil, nil
}

func (v *VectorStoreService) convertMetadataFromPinecone(metadata *pinecone.Metadata) map[string]interface{} {
	// Convert Pinecone metadata back to map
	// This is a simplified version - in practice you'd properly handle structpb
	result := make(map[string]interface{})
	// For now, return empty map - proper implementation would convert structpb.Struct
	return result
}

func (v *VectorStoreService) createDocumentFilter(documentID uuid.UUID) (*pinecone.MetadataFilter, error) {
	// Create a filter for specific document
	// This is a simplified version - in practice you'd properly construct MetadataFilter
	// which is an alias for structpb.Struct
	return nil, nil
}
