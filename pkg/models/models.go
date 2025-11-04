package models

import "time"

type Document struct {
	ID          string            `json:"id" db:"id"`
	Title       string            `json:"title" db:"title"`
	Content     string            `json:"content" db:"content"`
	Source      string            `json:"source" db:"source"`
	SourceType  string            `json:"source_type" db:"source_type"`
	Metadata    map[string]string `json:"metadata" db:"metadata"`
	Embedding   []float32         `json:"embedding,omitempty" db:"embedding"`
	CreatedAt   time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at" db:"updated_at"`
	ChunkIndex  int               `json:"chunk_index" db:"chunk_index"`
	TotalChunks int               `json:"total_chunks" db:"total_chunks"`
}

type SearchResult struct {
	Document   Document  `json:"document"`
	Score      float64   `json:"score"`
	Highlights []string  `json:"highlights,omitempty"`
}

type SearchRequest struct {
	Query       string            `json:"query"`
	Limit       int               `json:"limit,omitempty"`
	Threshold   float64           `json:"threshold,omitempty"`
	Filters     map[string]string `json:"filters,omitempty"`
	SourceTypes []string          `json:"source_types,omitempty"`
}

type SearchResponse struct {
	Query   string         `json:"query"`
	Results []SearchResult `json:"results"`
	Total   int            `json:"total"`
	TimeTaken string       `json:"time_taken"`
}

type QARequest struct {
	Question    string            `json:"question"`
	Context     []string          `json:"context,omitempty"`
	MaxTokens   int               `json:"max_tokens,omitempty"`
	Temperature float64           `json:"temperature,omitempty"`
	Filters     map[string]string `json:"filters,omitempty"`
}

type QAResponse struct {
	Question      string         `json:"question"`
	Answer        string         `json:"answer"`
	Sources       []SearchResult `json:"sources"`
	Confidence    float64        `json:"confidence"`
	TokensUsed    int            `json:"tokens_used"`
	TimeTaken     string         `json:"time_taken"`
}

type ProcessDocumentRequest struct {
	Content    string            `json:"content,omitempty"`
	URL        string            `json:"url,omitempty"`
	FilePath   string            `json:"file_path,omitempty"`
	Title      string            `json:"title,omitempty"`
	Source     string            `json:"source,omitempty"`
	SourceType string            `json:"source_type,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	ChunkSize  int               `json:"chunk_size,omitempty"`
	Overlap    int               `json:"overlap,omitempty"`
}

type ProcessDocumentResponse struct {
	DocumentID  string    `json:"document_id"`
	ChunksCount int       `json:"chunks_count"`
	ProcessedAt time.Time `json:"processed_at"`
	TimeTaken   string    `json:"time_taken"`
}

type EmbeddingRequest struct {
	Text string `json:"text"`
}

type EmbeddingResponse struct {
	Embedding []float32 `json:"embedding"`
	Model     string    `json:"model"`
	Usage     struct {
		PromptTokens int `json:"prompt_tokens"`
		TotalTokens  int `json:"total_tokens"`
	} `json:"usage"`
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Messages    []ChatMessage `json:"messages"`
	Model       string        `json:"model,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Temperature float64       `json:"temperature,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
}

type ChatResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int         `json:"index"`
		Message ChatMessage `json:"message"`
		Reason  string      `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}