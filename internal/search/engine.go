package search

import (
	"context"
	"fmt"
	"llm-vector-search/internal/openai"
	"llm-vector-search/internal/vector"
	"llm-vector-search/pkg/models"
	"time"

	"go.uber.org/zap"
)

type Engine struct {
	openaiClient *openai.Client
	vectorStore  vector.VectorStore
	logger       *zap.Logger
}

func NewEngine(openaiClient *openai.Client, vectorStore vector.VectorStore, logger *zap.Logger) *Engine {
	return &Engine{
		openaiClient: openaiClient,
		vectorStore:  vectorStore,
		logger:       logger,
	}
}

func (e *Engine) Search(ctx context.Context, req *models.SearchRequest) (*models.SearchResponse, error) {
	startTime := time.Now()

	if req.Query == "" {
		return nil, fmt.Errorf("search query cannot be empty")
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	threshold := req.Threshold
	if threshold <= 0 {
		threshold = 0.5
	}

	queryEmbedding, err := e.openaiClient.CreateEmbedding(ctx, req.Query)
	if err != nil {
		e.logger.Error("Failed to create embedding for search query", zap.Error(err), zap.String("query", req.Query))
		return nil, fmt.Errorf("failed to create embedding for query: %w", err)
	}

	filters := req.Filters
	if filters == nil {
		filters = make(map[string]string)
	}

	if len(req.SourceTypes) > 0 {
		if len(req.SourceTypes) == 1 {
			filters["source_type"] = req.SourceTypes[0]
		}
	}

	results, err := e.vectorStore.Search(ctx, queryEmbedding, limit, threshold, filters)
	if err != nil {
		e.logger.Error("Failed to search vector store", zap.Error(err), zap.String("query", req.Query))
		return nil, fmt.Errorf("failed to search vector store: %w", err)
	}

	for i := range results {
		results[i].Highlights = e.generateHighlights(req.Query, results[i].Document.Content)
	}

	e.logger.Info("Search completed",
		zap.String("query", req.Query),
		zap.Int("results_count", len(results)),
		zap.Duration("time_taken", time.Since(startTime)),
	)

	return &models.SearchResponse{
		Query:     req.Query,
		Results:   results,
		Total:     len(results),
		TimeTaken: time.Since(startTime).String(),
	}, nil
}

func (e *Engine) SearchSimilarDocuments(ctx context.Context, documentID string, limit int) ([]models.SearchResult, error) {
	doc, err := e.vectorStore.GetByID(ctx, documentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get document: %w", err)
	}

	if len(doc.Embedding) == 0 {
		embedding, err := e.openaiClient.CreateEmbedding(ctx, doc.Content)
		if err != nil {
			return nil, fmt.Errorf("failed to create embedding for document: %w", err)
		}
		doc.Embedding = embedding
	}

	if limit <= 0 {
		limit = 10
	}

	results, err := e.vectorStore.Search(ctx, doc.Embedding, limit+1, 0.5, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to search for similar documents: %w", err)
	}

	var filteredResults []models.SearchResult
	for _, result := range results {
		if result.Document.ID != documentID {
			filteredResults = append(filteredResults, result)
		}
	}

	if len(filteredResults) > limit {
		filteredResults = filteredResults[:limit]
	}

	return filteredResults, nil
}

func (e *Engine) generateHighlights(query string, content string) []string {
	var highlights []string

	queryWords := e.extractWords(query)
	contentWords := e.extractWords(content)

	for i, word := range contentWords {
		for _, queryWord := range queryWords {
			if e.fuzzyMatch(word, queryWord) {
				start := i - 2
				if start < 0 {
					start = 0
				}
				end := i + 3
				if end > len(contentWords) {
					end = len(contentWords)
				}

				highlight := ""
				for j := start; j < end; j++ {
					if j == i {
						highlight += "**" + contentWords[j] + "** "
					} else {
						highlight += contentWords[j] + " "
					}
				}

				highlights = append(highlights, highlight)
				break
			}
		}

		if len(highlights) >= 3 {
			break
		}
	}

	return highlights
}

func (e *Engine) extractWords(text string) []string {
	var words []string
	var current string

	for _, char := range text {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') {
			current += string(char)
		} else {
			if current != "" {
				words = append(words, current)
				current = ""
			}
		}
	}

	if current != "" {
		words = append(words, current)
	}

	return words
}

func (e *Engine) fuzzyMatch(word1, word2 string) bool {
	if len(word1) < 3 || len(word2) < 3 {
		return word1 == word2
	}

	word1 = e.toLowerCase(word1)
	word2 = e.toLowerCase(word2)

	if word1 == word2 {
		return true
	}

	if e.contains(word1, word2) || e.contains(word2, word1) {
		return true
	}

	return false
}

func (e *Engine) toLowerCase(s string) string {
	var result string
	for _, char := range s {
		if char >= 'A' && char <= 'Z' {
			result += string(char + 32)
		} else {
			result += string(char)
		}
	}
	return result
}

func (e *Engine) contains(s1, s2 string) bool {
	if len(s2) > len(s1) {
		return false
	}

	for i := 0; i <= len(s1)-len(s2); i++ {
		match := true
		for j := 0; j < len(s2); j++ {
			if s1[i+j] != s2[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}