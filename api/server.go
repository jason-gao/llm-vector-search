package api

import (
	"llm-vector-search/internal/document"
	"llm-vector-search/internal/qa"
	"llm-vector-search/internal/search"
	"llm-vector-search/pkg/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Server struct {
	*Handler
	documentProcessor *document.Processor
	searchEngine      *search.Engine
	qaEngine          *qa.Engine
}

func NewServer(handler *Handler, docProcessor *document.Processor, searchEngine *search.Engine, qaEngine *qa.Engine) *Server {
	return &Server{
		Handler:           handler,
		documentProcessor: docProcessor,
		searchEngine:      searchEngine,
		qaEngine:          qaEngine,
	}
}

func (s *Server) SetupRoutes() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.Use(s.CORSMiddleware())
	router.Use(s.LoggingMiddleware())
	router.Use(s.RecoveryMiddleware())

	// Health check
	router.GET("/health", s.HealthCheck)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Document processing
		v1.POST("/documents", s.ProcessDocument)
		v1.GET("/documents/:id", s.GetDocument)
		v1.DELETE("/documents/:id", s.DeleteDocument)

		// Search
		v1.GET("/search", s.Search)
		v1.POST("/search", s.SearchPost)
		v1.GET("/documents/:id/similar", s.SearchSimilar)

		// Q&A
		v1.POST("/qa", s.Answer)
		v1.POST("/qa/followup", s.GenerateFollowUp)

		// Embeddings
		v1.POST("/embeddings", s.CreateEmbedding)
	}

	return router
}

func (s *Server) HealthCheck(c *gin.Context) {
	s.RespondWithJSON(c, http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "llm-vector-search",
		"version": "1.0.0",
	})
}

func (s *Server) ProcessDocument(c *gin.Context) {
	s.LogRequest(c)

	var req models.ProcessDocumentRequest
	if err := s.ParseJSON(c, &req); err != nil {
		return
	}

	if err := s.ValidateProcessDocumentRequest(&req); err != nil {
		s.RespondWithError(c, http.StatusBadRequest, err.Error())
		return
	}

	response, err := s.documentProcessor.ProcessDocument(c.Request.Context(), &req)
	if err != nil {
		s.RespondWithError(c, http.StatusInternalServerError, "Failed to process document: "+err.Error())
		return
	}

	s.RespondWithJSON(c, http.StatusOK, response)
}

func (s *Server) GetDocument(c *gin.Context) {
	s.LogRequest(c)

	id := c.Param("id")
	if id == "" {
		s.RespondWithError(c, http.StatusBadRequest, "Document ID is required")
		return
	}

	// This would require implementing GetByID in the document processor
	s.RespondWithError(c, http.StatusNotImplemented, "Get document by ID not implemented")
}

func (s *Server) DeleteDocument(c *gin.Context) {
	s.LogRequest(c)

	id := c.Param("id")
	if id == "" {
		s.RespondWithError(c, http.StatusBadRequest, "Document ID is required")
		return
	}

	// This would require implementing Delete in the document processor
	s.RespondWithError(c, http.StatusNotImplemented, "Delete document not implemented")
}

func (s *Server) Search(c *gin.Context) {
	s.LogRequest(c)

	req := &models.SearchRequest{
		Query:     s.GetQueryParam(c, "q", ""),
		Limit:     s.GetIntQueryParam(c, "limit", 10),
		Threshold: s.GetFloatQueryParam(c, "threshold", 0.5),
		Filters:   make(map[string]string),
	}

	if sourceType := s.GetQueryParam(c, "source_type", ""); sourceType != "" {
		req.Filters["source_type"] = sourceType
	}

	if source := s.GetQueryParam(c, "source", ""); source != "" {
		req.Filters["source"] = source
	}

	if err := s.ValidateSearchRequest(req); err != nil {
		s.RespondWithError(c, http.StatusBadRequest, err.Error())
		return
	}

	response, err := s.searchEngine.Search(c.Request.Context(), req)
	if err != nil {
		s.RespondWithError(c, http.StatusInternalServerError, "Search failed: "+err.Error())
		return
	}

	s.RespondWithJSON(c, http.StatusOK, response)
}

func (s *Server) SearchPost(c *gin.Context) {
	s.LogRequest(c)

	var req models.SearchRequest
	if err := s.ParseJSON(c, &req); err != nil {
		return
	}

	if err := s.ValidateSearchRequest(&req); err != nil {
		s.RespondWithError(c, http.StatusBadRequest, err.Error())
		return
	}

	response, err := s.searchEngine.Search(c.Request.Context(), &req)
	if err != nil {
		s.RespondWithError(c, http.StatusInternalServerError, "Search failed: "+err.Error())
		return
	}

	s.RespondWithJSON(c, http.StatusOK, response)
}

func (s *Server) SearchSimilar(c *gin.Context) {
	s.LogRequest(c)

	id := c.Param("id")
	if id == "" {
		s.RespondWithError(c, http.StatusBadRequest, "Document ID is required")
		return
	}

	limit := s.GetIntQueryParam(c, "limit", 10)

	results, err := s.searchEngine.SearchSimilarDocuments(c.Request.Context(), id, limit)
	if err != nil {
		s.RespondWithError(c, http.StatusInternalServerError, "Similar search failed: "+err.Error())
		return
	}

	s.RespondWithJSON(c, http.StatusOK, gin.H{
		"document_id": id,
		"results":     results,
		"total":       len(results),
	})
}

func (s *Server) Answer(c *gin.Context) {
	s.LogRequest(c)

	var req models.QARequest
	if err := s.ParseJSON(c, &req); err != nil {
		return
	}

	if err := s.ValidateQARequest(&req); err != nil {
		s.RespondWithError(c, http.StatusBadRequest, err.Error())
		return
	}

	response, err := s.qaEngine.Answer(c.Request.Context(), &req)
	if err != nil {
		s.RespondWithError(c, http.StatusInternalServerError, "Failed to generate answer: "+err.Error())
		return
	}

	s.RespondWithJSON(c, http.StatusOK, response)
}

func (s *Server) GenerateFollowUp(c *gin.Context) {
	s.LogRequest(c)

	var req struct {
		Question string `json:"question"`
		Answer   string `json:"answer"`
	}

	if err := s.ParseJSON(c, &req); err != nil {
		return
	}

	if req.Question == "" || req.Answer == "" {
		s.RespondWithError(c, http.StatusBadRequest, "Question and answer are required")
		return
	}

	questions, err := s.qaEngine.GenerateFollowUpQuestions(c.Request.Context(), req.Question, req.Answer)
	if err != nil {
		s.RespondWithError(c, http.StatusInternalServerError, "Failed to generate follow-up questions: "+err.Error())
		return
	}

	s.RespondWithJSON(c, http.StatusOK, gin.H{
		"follow_up_questions": questions,
	})
}

func (s *Server) CreateEmbedding(c *gin.Context) {
	s.LogRequest(c)

	var req models.EmbeddingRequest
	if err := s.ParseJSON(c, &req); err != nil {
		return
	}

	if req.Text == "" {
		s.RespondWithError(c, http.StatusBadRequest, "Text is required")
		return
	}

	s.RespondWithError(c, http.StatusNotImplemented, "Create embedding endpoint not implemented")
}