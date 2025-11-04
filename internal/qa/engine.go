package qa

import (
	"context"
	"fmt"
	"llm-vector-search/internal/openai"
	"llm-vector-search/internal/search"
	"llm-vector-search/pkg/models"
	"strings"
	"time"

	"go.uber.org/zap"
)

type Engine struct {
	openaiClient *openai.Client
	searchEngine *search.Engine
	logger       *zap.Logger
}

func NewEngine(openaiClient *openai.Client, searchEngine *search.Engine, logger *zap.Logger) *Engine {
	return &Engine{
		openaiClient: openaiClient,
		searchEngine: searchEngine,
		logger:       logger,
	}
}

func (e *Engine) Answer(ctx context.Context, req *models.QARequest) (*models.QAResponse, error) {
	startTime := time.Now()

	if req.Question == "" {
		return nil, fmt.Errorf("question cannot be empty")
	}

	var contextTexts []string
	var sources []models.SearchResult

	if len(req.Context) > 0 {
		contextTexts = req.Context
	} else {
		searchReq := &models.SearchRequest{
			Query:       req.Question,
			Limit:       5,
			Threshold:   0.6,
			Filters:     req.Filters,
		}

		searchResp, err := e.searchEngine.Search(ctx, searchReq)
		if err != nil {
			e.logger.Error("Failed to search for context", zap.Error(err), zap.String("question", req.Question))
			return nil, fmt.Errorf("failed to search for context: %w", err)
		}

		sources = searchResp.Results
		for _, result := range searchResp.Results {
			contextTexts = append(contextTexts, result.Document.Content)
		}
	}

	if len(contextTexts) == 0 {
		contextTexts = []string{"No relevant context found in the knowledge base."}
	}

	answer, tokensUsed, err := e.generateAnswer(ctx, req.Question, contextTexts, req.MaxTokens, req.Temperature)
	if err != nil {
		e.logger.Error("Failed to generate answer", zap.Error(err), zap.String("question", req.Question))
		return nil, fmt.Errorf("failed to generate answer: %w", err)
	}

	confidence := e.calculateConfidence(req.Question, answer, sources)

	e.logger.Info("Q&A completed",
		zap.String("question", req.Question),
		zap.Int("context_count", len(contextTexts)),
		zap.Int("tokens_used", tokensUsed),
		zap.Float64("confidence", confidence),
		zap.Duration("time_taken", time.Since(startTime)),
	)

	return &models.QAResponse{
		Question:   req.Question,
		Answer:     answer,
		Sources:    sources,
		Confidence: confidence,
		TokensUsed: tokensUsed,
		TimeTaken:  time.Since(startTime).String(),
	}, nil
}

func (e *Engine) generateAnswer(ctx context.Context, question string, contextTexts []string, maxTokens int, temperature float64) (string, int, error) {
	if maxTokens <= 0 {
		maxTokens = 500
	}
	if temperature < 0 {
		temperature = 0.7
	}

	contextText := strings.Join(contextTexts, "\n\n---\n\n")

	systemPrompt := `You are a helpful AI assistant that answers questions based on the provided context.

Instructions:
1. Use the provided context to answer the question accurately and concisely
2. If the context doesn't contain enough information to answer completely, say so clearly
3. Don't make up information that isn't in the context
4. Provide specific details from the context when possible
5. If the question cannot be answered from the context, explain what information would be needed

Be helpful, accurate, and honest in your responses.`

	userPrompt := fmt.Sprintf(`Context:
%s

Question: %s

Please provide a comprehensive answer based on the context above.`, contextText, question)

	messages := []models.ChatMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	response, err := e.openaiClient.Chat(ctx, messages)
	if err != nil {
		return "", 0, err
	}

	if len(response.Choices) == 0 {
		return "", 0, fmt.Errorf("no response choices returned")
	}

	answer := response.Choices[0].Message.Content
	tokensUsed := response.Usage.TotalTokens

	return answer, tokensUsed, nil
}

func (e *Engine) calculateConfidence(question string, answer string, sources []models.SearchResult) float64 {
	if len(sources) == 0 {
		return 0.1
	}

	if strings.Contains(strings.ToLower(answer), "i don't know") ||
		strings.Contains(strings.ToLower(answer), "cannot answer") ||
		strings.Contains(strings.ToLower(answer), "not enough information") {
		return 0.2
	}

	totalScore := 0.0
	for _, source := range sources {
		totalScore += source.Score
	}
	avgScore := totalScore / float64(len(sources))

	answerLength := len(strings.Fields(answer))
	lengthFactor := 1.0
	if answerLength < 10 {
		lengthFactor = 0.7
	} else if answerLength > 100 {
		lengthFactor = 0.9
	}

	sourceFactor := 1.0
	if len(sources) < 2 {
		sourceFactor = 0.8
	} else if len(sources) >= 3 {
		sourceFactor = 1.1
	}

	confidence := avgScore * lengthFactor * sourceFactor

	if confidence > 1.0 {
		confidence = 1.0
	}
	if confidence < 0.0 {
		confidence = 0.0
	}

	return confidence
}

func (e *Engine) GenerateFollowUpQuestions(ctx context.Context, question string, answer string) ([]string, error) {
	prompt := fmt.Sprintf(`Based on the following question and answer, generate 3 relevant follow-up questions that a user might ask:

Original Question: %s

Answer: %s

Generate follow-up questions that:
1. Dig deeper into the topic
2. Ask for related information
3. Seek clarification or examples

Return only the questions, one per line, without numbering.`, question, answer)

	messages := []models.ChatMessage{
		{Role: "user", Content: prompt},
	}

	response, err := e.openaiClient.Chat(ctx, messages)
	if err != nil {
		return nil, err
	}

	if len(response.Choices) == 0 {
		return nil, fmt.Errorf("no response choices returned")
	}

	content := response.Choices[0].Message.Content
	lines := strings.Split(content, "\n")

	var questions []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && strings.HasSuffix(line, "?") {
			questions = append(questions, line)
		}
	}

	return questions, nil
}