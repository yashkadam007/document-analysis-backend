package utils

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

type TextChunker struct {
	ChunkSize    int
	ChunkOverlap int
}

func NewTextChunker(chunkSize, chunkOverlap int) *TextChunker {
	return &TextChunker{
		ChunkSize:    chunkSize,
		ChunkOverlap: chunkOverlap,
	}
}

func (tc *TextChunker) ChunkText(text string) []string {
	// Clean and normalize the text
	text = tc.cleanText(text)

	// If text is smaller than chunk size, return as single chunk
	if utf8.RuneCountInString(text) <= tc.ChunkSize {
		return []string{text}
	}

	var chunks []string

	// Try to split by paragraphs first
	paragraphs := tc.splitByParagraphs(text)

	currentChunk := ""

	for _, paragraph := range paragraphs {
		// If adding this paragraph would exceed chunk size
		if utf8.RuneCountInString(currentChunk+paragraph) > tc.ChunkSize {
			// If we have a current chunk, save it
			if currentChunk != "" {
				chunks = append(chunks, strings.TrimSpace(currentChunk))

				// Start new chunk with overlap from the end of current chunk
				if tc.ChunkOverlap > 0 {
					currentChunk = tc.getOverlapText(currentChunk, tc.ChunkOverlap)
				} else {
					currentChunk = ""
				}
			}

			// If paragraph itself is too large, split it by sentences
			if utf8.RuneCountInString(paragraph) > tc.ChunkSize {
				sentenceChunks := tc.chunkBySentences(paragraph)
				for i, sentenceChunk := range sentenceChunks {
					if i == 0 && currentChunk != "" {
						chunks = append(chunks, strings.TrimSpace(currentChunk+sentenceChunk))
						currentChunk = ""
					} else {
						chunks = append(chunks, strings.TrimSpace(sentenceChunk))
					}
				}
			} else {
				currentChunk += paragraph
			}
		} else {
			currentChunk += paragraph
		}
	}

	// Add the last chunk if it exists
	if currentChunk != "" {
		chunks = append(chunks, strings.TrimSpace(currentChunk))
	}

	return tc.filterEmptyChunks(chunks)
}

func (tc *TextChunker) cleanText(text string) string {
	// Remove excessive whitespace
	re := regexp.MustCompile(`\s+`)
	text = re.ReplaceAllString(text, " ")

	// Remove non-printable characters except newlines and tabs
	re = regexp.MustCompile(`[^\x20-\x7E\n\t\u00A0-\uFFFF]`)
	text = re.ReplaceAllString(text, "")

	return strings.TrimSpace(text)
}

func (tc *TextChunker) splitByParagraphs(text string) []string {
	// Split by double newlines (paragraph breaks)
	paragraphs := regexp.MustCompile(`\n\s*\n`).Split(text, -1)

	var result []string
	for _, p := range paragraphs {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			result = append(result, trimmed+"\n\n")
		}
	}

	return result
}

func (tc *TextChunker) chunkBySentences(text string) []string {
	// Simple sentence splitting by periods, exclamation marks, and question marks
	sentences := regexp.MustCompile(`[.!?]+\s+`).Split(text, -1)

	var chunks []string
	currentChunk := ""

	for _, sentence := range sentences {
		sentence = strings.TrimSpace(sentence)
		if sentence == "" {
			continue
		}

		if utf8.RuneCountInString(currentChunk+sentence) > tc.ChunkSize {
			if currentChunk != "" {
				chunks = append(chunks, strings.TrimSpace(currentChunk))
				currentChunk = ""
			}

			// If single sentence is too large, split by character count
			if utf8.RuneCountInString(sentence) > tc.ChunkSize {
				chunks = append(chunks, tc.splitByCharacters(sentence)...)
			} else {
				currentChunk = sentence + ". "
			}
		} else {
			currentChunk += sentence + ". "
		}
	}

	if currentChunk != "" {
		chunks = append(chunks, strings.TrimSpace(currentChunk))
	}

	return chunks
}

func (tc *TextChunker) splitByCharacters(text string) []string {
	var chunks []string
	runes := []rune(text)

	for i := 0; i < len(runes); i += tc.ChunkSize {
		end := i + tc.ChunkSize
		if end > len(runes) {
			end = len(runes)
		}
		chunks = append(chunks, string(runes[i:end]))
	}

	return chunks
}

func (tc *TextChunker) getOverlapText(text string, overlapSize int) string {
	runes := []rune(text)
	if len(runes) <= overlapSize {
		return text
	}

	start := len(runes) - overlapSize
	return string(runes[start:])
}

func (tc *TextChunker) filterEmptyChunks(chunks []string) []string {
	var result []string
	for _, chunk := range chunks {
		if trimmed := strings.TrimSpace(chunk); trimmed != "" && utf8.RuneCountInString(trimmed) > 10 {
			result = append(result, trimmed)
		}
	}
	return result
}
