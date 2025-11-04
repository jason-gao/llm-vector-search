package main

import (
	"fmt"
	"llm-vector-search/api"
	"llm-vector-search/internal/config"
	"llm-vector-search/internal/document"
	"llm-vector-search/internal/openai"
	"llm-vector-search/internal/qa"
	"llm-vector-search/internal/search"
	"llm-vector-search/internal/vector"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
)

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatal("Failed to initialize logger:", err)
	}
	defer logger.Sync()

	cfg, err := config.LoadConfig("")
	if err != nil {
		logger.Fatal("Failed to load config", zap.Error(err))
	}

	openaiClient := openai.NewClient(&cfg.OpenAI, logger)

	vectorStore, err := vector.NewVectorStore(&cfg.Vector, &cfg.Database, logger)
	if err != nil {
		logger.Fatal("Failed to create vector store", zap.Error(err))
	}
	defer vectorStore.Close()

	docProcessor := document.NewProcessor(openaiClient, vectorStore, logger)
	searchEngine := search.NewEngine(openaiClient, vectorStore, logger)
	qaEngine := qa.NewEngine(openaiClient, searchEngine, logger)

	handler := api.NewHandler(logger)
	server := api.NewServer(handler, docProcessor, searchEngine, qaEngine)

	router := server.SetupRoutes()

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("Starting server", zap.String("address", addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	if err := srv.Close(); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited")
}