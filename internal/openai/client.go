package openai

import (
	"context"
	"fmt"
	"llm-vector-search/internal/config"
	"llm-vector-search/pkg/models"

	"github.com/sashabaranov/go-openai"
	"go.uber.org/zap"
)

type Client struct {
	client *openai.Client
	config *config.OpenAIConfig
	logger *zap.Logger
}

func NewClient(cfg *config.OpenAIConfig, logger *zap.Logger) *Client {
	client := openai.NewClient(cfg.APIKey)
	return &Client{
		client: client,
		config: cfg,
		logger: logger,
	}
}

func (c *Client) CreateEmbedding(ctx context.Context, text string) ([]float32, error) {
	req := openai.EmbeddingRequest{
		Input: []string{text},
		Model: openai.EmbeddingModel(c.config.EmbedModel),
	}

	resp, err := c.client.CreateEmbeddings(ctx, req)
	if err != nil {
		c.logger.Error("Failed to create embedding", zap.Error(err), zap.String("text", text[:min(100, len(text))]))
		return nil, fmt.Errorf("failed to create embedding: %w", err)
	}

	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("no embeddings returned")
	}

	return resp.Data[0].Embedding, nil
}

func (c *Client) CreateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, fmt.Errorf("no texts provided")
	}

	req := openai.EmbeddingRequest{
		Input: texts,
		Model: openai.EmbeddingModel(c.config.EmbedModel),
	}

	resp, err := c.client.CreateEmbeddings(ctx, req)
	if err != nil {
		c.logger.Error("Failed to create embeddings", zap.Error(err), zap.Int("texts_count", len(texts)))
		return nil, fmt.Errorf("failed to create embeddings: %w", err)
	}

	if len(resp.Data) != len(texts) {
		return nil, fmt.Errorf("expected %d embeddings, got %d", len(texts), len(resp.Data))
	}

	embeddings := make([][]float32, len(resp.Data))
	for i, data := range resp.Data {
		embeddings[i] = data.Embedding
	}

	return embeddings, nil
}

func (c *Client) Chat(ctx context.Context, messages []models.ChatMessage) (*models.ChatResponse, error) {
	openaiMessages := make([]openai.ChatCompletionMessage, len(messages))
	for i, msg := range messages {
		openaiMessages[i] = openai.ChatCompletionMessage{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}

	req := openai.ChatCompletionRequest{
		Model:       c.config.Model,
		Messages:    openaiMessages,
		MaxTokens:   c.config.MaxTokens,
		Temperature: float32(c.config.Temperature),
	}

	resp, err := c.client.CreateChatCompletion(ctx, req)
	if err != nil {
		c.logger.Error("Failed to create chat completion", zap.Error(err))
		return nil, fmt.Errorf("failed to create chat completion: %w", err)
	}

	response := &models.ChatResponse{
		ID:      resp.ID,
		Object:  resp.Object,
		Created: resp.Created,
		Model:   resp.Model,
		Usage: struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		}{
			PromptTokens:     resp.Usage.PromptTokens,
			CompletionTokens: resp.Usage.CompletionTokens,
			TotalTokens:      resp.Usage.TotalTokens,
		},
	}

	response.Choices = make([]struct {
		Index   int                `json:"index"`
		Message models.ChatMessage `json:"message"`
		Reason  string             `json:"finish_reason"`
	}, len(resp.Choices))

	for i, choice := range resp.Choices {
		response.Choices[i] = struct {
			Index   int                `json:"index"`
			Message models.ChatMessage `json:"message"`
			Reason  string             `json:"finish_reason"`
		}{
			Index: choice.Index,
			Message: models.ChatMessage{
				Role:    choice.Message.Role,
				Content: choice.Message.Content,
			},
			Reason: choice.FinishReason,
		}
	}

	return response, nil
}

func (c *Client) GenerateAnswer(ctx context.Context, question string, context []string) (string, error) {
	contextText := ""
	for i, ctx := range context {
		contextText += fmt.Sprintf("Context %d:\n%s\n\n", i+1, ctx)
	}

	systemPrompt := "You are a helpful AI assistant. Use the provided context to answer questions accurately and concisely. If the context doesn't contain enough information to answer the question, say so clearly."

	messages := []models.ChatMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: fmt.Sprintf("Context:\n%s\n\nQuestion: %s", contextText, question)},
	}

	response, err := c.Chat(ctx, messages)
	if err != nil {
		return "", err
	}

	if len(response.Choices) == 0 {
		return "", fmt.Errorf("no response choices returned")
	}

	return response.Choices[0].Message.Content, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}