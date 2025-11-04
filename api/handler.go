package api

import (
	"encoding/json"
	"llm-vector-search/pkg/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handler struct {
	logger *zap.Logger
}

func NewHandler(logger *zap.Logger) *Handler {
	return &Handler{
		logger: logger,
	}
}

func (h *Handler) RespondWithError(c *gin.Context, code int, message string) {
	h.logger.Error("API error", zap.Int("status_code", code), zap.String("message", message))
	c.JSON(code, gin.H{"error": message})
}

func (h *Handler) RespondWithJSON(c *gin.Context, code int, payload interface{}) {
	c.JSON(code, payload)
}

func (h *Handler) ParseJSON(c *gin.Context, dest interface{}) error {
	if err := c.ShouldBindJSON(dest); err != nil {
		h.RespondWithError(c, http.StatusBadRequest, "Invalid JSON payload: "+err.Error())
		return err
	}
	return nil
}

func (h *Handler) GetQueryParam(c *gin.Context, key string, defaultValue string) string {
	value := c.Query(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func (h *Handler) GetIntQueryParam(c *gin.Context, key string, defaultValue int) int {
	value := c.Query(key)
	if value == "" {
		return defaultValue
	}

	intValue, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return intValue
}

func (h *Handler) GetFloatQueryParam(c *gin.Context, key string, defaultValue float64) float64 {
	value := c.Query(key)
	if value == "" {
		return defaultValue
	}

	floatValue, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return defaultValue
	}
	return floatValue
}

func (h *Handler) ValidateSearchRequest(req *models.SearchRequest) error {
	if req.Query == "" {
		return &ValidationError{Message: "query is required"}
	}

	if req.Limit < 0 {
		return &ValidationError{Message: "limit must be non-negative"}
	}

	if req.Limit > 100 {
		return &ValidationError{Message: "limit cannot exceed 100"}
	}

	if req.Threshold < 0 || req.Threshold > 1 {
		return &ValidationError{Message: "threshold must be between 0 and 1"}
	}

	return nil
}

func (h *Handler) ValidateQARequest(req *models.QARequest) error {
	if req.Question == "" {
		return &ValidationError{Message: "question is required"}
	}

	if req.MaxTokens < 0 {
		return &ValidationError{Message: "max_tokens must be non-negative"}
	}

	if req.MaxTokens > 4000 {
		return &ValidationError{Message: "max_tokens cannot exceed 4000"}
	}

	if req.Temperature < 0 || req.Temperature > 2 {
		return &ValidationError{Message: "temperature must be between 0 and 2"}
	}

	return nil
}

func (h *Handler) ValidateProcessDocumentRequest(req *models.ProcessDocumentRequest) error {
	if req.Content == "" && req.URL == "" && req.FilePath == "" {
		return &ValidationError{Message: "content, url, or file_path is required"}
	}

	if req.ChunkSize < 0 {
		return &ValidationError{Message: "chunk_size must be non-negative"}
	}

	if req.ChunkSize > 10000 {
		return &ValidationError{Message: "chunk_size cannot exceed 10000"}
	}

	if req.Overlap < 0 {
		return &ValidationError{Message: "overlap must be non-negative"}
	}

	if req.Overlap >= req.ChunkSize && req.ChunkSize > 0 {
		return &ValidationError{Message: "overlap must be less than chunk_size"}
	}

	return nil
}

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func (h *Handler) LogRequest(c *gin.Context) {
	h.logger.Info("API request",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("query", c.Request.URL.RawQuery),
		zap.String("user_agent", c.Request.UserAgent()),
		zap.String("remote_addr", c.ClientIP()),
	)
}

func (h *Handler) CORSMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})
}

func (h *Handler) LoggingMiddleware() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return ""
	})
}

func (h *Handler) RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		h.logger.Error("Panic recovered",
			zap.Any("recovered", recovered),
			zap.String("path", c.Request.URL.Path),
			zap.String("method", c.Request.Method),
		)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": "Internal server error",
		})
	})
}