package services

import (
	"context"
	"fmt"
	"log"
	"strings"

	"document-analysis-backend/models"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type LLMService struct {
	client *genai.Client
}

func NewLLMService(apiKey string) (*LLMService, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	return &LLMService{
		client: client,
	}, nil
}

func (l *LLMService) GenerateAnswer(ctx context.Context, question string, relevantChunks []models.ChunkWithScore) (string, error) {
	if len(relevantChunks) == 0 {
		return "", fmt.Errorf("no relevant chunks provided")
	}

	// Use Gemini Pro model
	model := l.client.GenerativeModel("gemini-1.5-flash")

	// Configure the model
	model.SetTemperature(0.3)
	model.SetMaxOutputTokens(1000)

	// Set system instruction
	model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{genai.Text(l.getSystemPrompt())},
	}

	// Construct the context from relevant chunks
	contextStr := l.buildContext(relevantChunks)

	// Create the prompt
	prompt := l.buildPrompt(question, contextStr)

	// Generate response
	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", fmt.Errorf("Gemini API error: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no response generated")
	}

	// Extract text from the first part
	answer := ""
	if textPart, ok := resp.Candidates[0].Content.Parts[0].(genai.Text); ok {
		answer = string(textPart)
	} else {
		return "", fmt.Errorf("unexpected response format")
	}

	answer = strings.TrimSpace(answer)
	log.Printf("Generated answer using Gemini")

	return answer, nil
}

func (l *LLMService) buildContext(chunks []models.ChunkWithScore) string {
	var contextParts []string

	for i, chunk := range chunks {
		// Include score information for better context
		contextPart := fmt.Sprintf("Document Excerpt %d (Relevance: %.2f):\n%s",
			i+1, chunk.Score, chunk.Content)
		contextParts = append(contextParts, contextPart)
	}

	return strings.Join(contextParts, "\n\n---\n\n")
}

func (l *LLMService) buildPrompt(question, context string) string {
	return fmt.Sprintf(`Based on the following document excerpts, please answer the user's question. Use only the information provided in the context. If the answer cannot be found in the provided context, please say so.

Context:
%s

Question: %s

Please provide a comprehensive answer based on the context above. If you reference specific information, try to indicate which document excerpt it came from.`, context, question)
}

func (l *LLMService) getSystemPrompt() string {
	return `You are a helpful AI assistant that answers questions based on provided document content. Your role is to:

1. Analyze the provided document excerpts carefully
2. Answer questions based strictly on the information in the context
3. Be clear and concise in your responses
4. If information is not available in the context, clearly state that
5. When possible, reference which part of the document your answer comes from
6. Maintain a professional and informative tone

Remember: Only use information from the provided context. Do not use external knowledge or make assumptions beyond what's explicitly stated in the documents.`
}

// GenerateAnswerWithHistory includes conversation history for better context
func (l *LLMService) GenerateAnswerWithHistory(ctx context.Context, question string, relevantChunks []models.ChunkWithScore, history []models.Conversation) (string, error) {
	if len(relevantChunks) == 0 {
		return "", fmt.Errorf("no relevant chunks provided")
	}

	// Use Gemini Pro model
	model := l.client.GenerativeModel("gemini-1.5-flash")

	// Configure the model
	model.SetTemperature(0.3)
	model.SetMaxOutputTokens(1000)

	// Set system instruction
	model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{genai.Text(l.getSystemPromptWithHistory())},
	}

	// Start a chat session with history
	cs := model.StartChat()

	// Add conversation history (limit to last 5 exchanges to avoid token limits)
	maxHistory := 5
	startIdx := 0
	if len(history) > maxHistory {
		startIdx = len(history) - maxHistory
	}

	for i := startIdx; i < len(history); i++ {
		cs.History = append(cs.History,
			&genai.Content{
				Parts: []genai.Part{genai.Text(history[i].Question)},
				Role:  "user",
			},
			&genai.Content{
				Parts: []genai.Part{genai.Text(history[i].Answer)},
				Role:  "model",
			},
		)
	}

	// Build document context and current question
	documentContext := l.buildContext(relevantChunks)
	currentPrompt := fmt.Sprintf(`Document Context:
%s

Current Question: %s`, documentContext, question)

	// Generate response with context
	resp, err := cs.SendMessage(ctx, genai.Text(currentPrompt))
	if err != nil {
		return "", fmt.Errorf("Gemini API error: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no response generated")
	}

	// Extract text from the first part
	answer := ""
	if textPart, ok := resp.Candidates[0].Content.Parts[0].(genai.Text); ok {
		answer = string(textPart)
	} else {
		return "", fmt.Errorf("unexpected response format")
	}

	answer = strings.TrimSpace(answer)
	log.Printf("Generated answer with history using Gemini")

	return answer, nil
}

func (l *LLMService) getSystemPromptWithHistory() string {
	return `You are a helpful AI assistant that answers questions based on provided document content. You maintain context from previous questions in the conversation while focusing on the current question.

Your role is to:
1. Use the document context provided with each question
2. Consider the conversation history for better understanding
3. Answer questions based strictly on the document information
4. Be clear and concise in your responses
5. If information is not available in the context, clearly state that
6. Reference relevant parts of the document when appropriate
7. Maintain consistency with previous answers while focusing on the current question

Remember: Always prioritize the document context over conversation history. Only use information from the provided documents.`
}

// SummarizeDocument generates a summary of the document based on its chunks
func (l *LLMService) SummarizeDocument(ctx context.Context, chunks []models.DocumentChunk) (string, error) {
	if len(chunks) == 0 {
		return "", fmt.Errorf("no chunks provided for summarization")
	}

	// Use Gemini Pro model
	model := l.client.GenerativeModel("gemini-1.5-flash")

	// Configure the model
	model.SetTemperature(0.3)
	model.SetMaxOutputTokens(800)

	// Set system instruction
	model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{genai.Text(`You are a helpful assistant that creates concise summaries of documents. 
		Create a well-structured summary that captures the main points, key findings, and important details from the provided content.`)},
	}

	// Take a representative sample of chunks for summarization
	maxChunks := 10
	selectedChunks := chunks
	if len(chunks) > maxChunks {
		// Take chunks from beginning, middle, and end
		step := len(chunks) / maxChunks
		selectedChunks = make([]models.DocumentChunk, 0, maxChunks)
		for i := 0; i < len(chunks); i += step {
			if len(selectedChunks) < maxChunks {
				selectedChunks = append(selectedChunks, chunks[i])
			}
		}
	}

	// Build content for summarization
	var content strings.Builder
	for i, chunk := range selectedChunks {
		content.WriteString(fmt.Sprintf("Section %d:\n%s\n\n", i+1, chunk.Content))
	}

	prompt := fmt.Sprintf(`Please provide a comprehensive summary of the following document content:

%s

Summary should include:
- Main topic/purpose
- Key points and findings
- Important details
- Any conclusions or recommendations

Keep the summary clear and well-organized.`, content.String())

	// Generate response
	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", fmt.Errorf("Gemini API error: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no response generated")
	}

	// Extract text from the first part
	summary := ""
	if textPart, ok := resp.Candidates[0].Content.Parts[0].(genai.Text); ok {
		summary = string(textPart)
	} else {
		return "", fmt.Errorf("unexpected response format")
	}

	summary = strings.TrimSpace(summary)
	log.Printf("Generated document summary using Gemini")

	return summary, nil
}

// Close closes the Gemini client
func (l *LLMService) Close() error {
	return l.client.Close()
}
