package main

import (
	"fmt"
	"llm-vector-search/internal/config"
	"llm-vector-search/internal/document"
	"llm-vector-search/internal/openai"
	"llm-vector-search/internal/qa"
	"llm-vector-search/internal/search"
	"llm-vector-search/internal/vector"
	"llm-vector-search/pkg/models"
	"os"

	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

var (
	configPath string
	logger     *zap.Logger
)

func init() {
	var err error
	logger, err = zap.NewProduction()
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize logger: %v", err))
	}
}

var rootCmd = &cobra.Command{
	Use:   "llm-vector-search",
	Short: "LLM Vector Search CLI",
	Long:  `A command-line interface for the LLM Vector Search application that provides document processing, semantic search, and intelligent Q&A capabilities.`,
}

var processCmd = &cobra.Command{
	Use:   "process",
	Short: "Process documents",
	Long:  `Process documents by extracting content, creating embeddings, and storing in vector database.`,
}

var processFileCmd = &cobra.Command{
	Use:   "file [path]",
	Short: "Process a file",
	Args:  cobra.ExactArgs(1),
	Run:   processFile,
}

var processURLCmd = &cobra.Command{
	Use:   "url [url]",
	Short: "Process a URL",
	Args:  cobra.ExactArgs(1),
	Run:   processURL,
}

var processTextCmd = &cobra.Command{
	Use:   "text [content]",
	Short: "Process text content",
	Args:  cobra.ExactArgs(1),
	Run:   processText,
}

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Search documents",
	Args:  cobra.ExactArgs(1),
	Run:   searchDocuments,
}

var qaCmd = &cobra.Command{
	Use:   "qa [question]",
	Short: "Ask a question",
	Args:  cobra.ExactArgs(1),
	Run:   askQuestion,
}

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start the API server",
	Run:   startServer,
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "", "config file path")

	// Process commands
	processCmd.AddCommand(processFileCmd)
	processCmd.AddCommand(processURLCmd)
	processCmd.AddCommand(processTextCmd)

	// Add flags for process commands
	processFileCmd.Flags().String("title", "", "Document title")
	processFileCmd.Flags().String("source-type", "", "Source type")
	processFileCmd.Flags().Int("chunk-size", 1000, "Chunk size")
	processFileCmd.Flags().Int("overlap", 100, "Overlap size")

	processURLCmd.Flags().String("title", "", "Document title")
	processURLCmd.Flags().String("source-type", "", "Source type")
	processURLCmd.Flags().Int("chunk-size", 1000, "Chunk size")
	processURLCmd.Flags().Int("overlap", 100, "Overlap size")

	processTextCmd.Flags().String("title", "", "Document title")
	processTextCmd.Flags().String("source", "", "Source identifier")
	processTextCmd.Flags().String("source-type", "", "Source type")
	processTextCmd.Flags().Int("chunk-size", 1000, "Chunk size")
	processTextCmd.Flags().Int("overlap", 100, "Overlap size")

	// Search command flags
	searchCmd.Flags().Int("limit", 10, "Maximum number of results")
	searchCmd.Flags().Float64("threshold", 0.5, "Similarity threshold")
	searchCmd.Flags().String("source-type", "", "Filter by source type")
	searchCmd.Flags().String("source", "", "Filter by source")

	// Q&A command flags
	qaCmd.Flags().Int("max-tokens", 500, "Maximum tokens for answer")
	qaCmd.Flags().Float64("temperature", 0.7, "Temperature for answer generation")

	// Server command flags
	serverCmd.Flags().String("host", "", "Server host")
	serverCmd.Flags().Int("port", 0, "Server port")

	rootCmd.AddCommand(processCmd)
	rootCmd.AddCommand(searchCmd)
	rootCmd.AddCommand(qaCmd)
	rootCmd.AddCommand(serverCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		logger.Fatal("Command execution failed", zap.Error(err))
	}
}

func initializeServices() (*document.Processor, *search.Engine, *qa.Engine, error) {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to load config: %w", err)
	}

	openaiClient := openai.NewClient(&cfg.OpenAI, logger)

	vectorStore, err := vector.NewVectorStore(&cfg.Vector, &cfg.Database, logger)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to create vector store: %w", err)
	}

	docProcessor := document.NewProcessor(openaiClient, vectorStore, logger)
	searchEngine := search.NewEngine(openaiClient, vectorStore, logger)
	qaEngine := qa.NewEngine(openaiClient, searchEngine, logger)

	return docProcessor, searchEngine, qaEngine, nil
}

func processFile(cmd *cobra.Command, args []string) {
	filePath := args[0]

	title, _ := cmd.Flags().GetString("title")
	sourceType, _ := cmd.Flags().GetString("source-type")
	chunkSize, _ := cmd.Flags().GetInt("chunk-size")
	overlap, _ := cmd.Flags().GetInt("overlap")

	docProcessor, _, _, err := initializeServices()
	if err != nil {
		logger.Fatal("Failed to initialize services", zap.Error(err))
	}

	req := &models.ProcessDocumentRequest{
		FilePath:   filePath,
		Title:      title,
		SourceType: sourceType,
		ChunkSize:  chunkSize,
		Overlap:    overlap,
	}

	response, err := docProcessor.ProcessDocument(cmd.Context(), req)
	if err != nil {
		logger.Fatal("Failed to process file", zap.Error(err))
	}

	fmt.Printf("✅ Document processed successfully!\n")
	fmt.Printf("Document ID: %s\n", response.DocumentID)
	fmt.Printf("Chunks created: %d\n", response.ChunksCount)
	fmt.Printf("Time taken: %s\n", response.TimeTaken)
}

func processURL(cmd *cobra.Command, args []string) {
	url := args[0]

	title, _ := cmd.Flags().GetString("title")
	sourceType, _ := cmd.Flags().GetString("source-type")
	chunkSize, _ := cmd.Flags().GetInt("chunk-size")
	overlap, _ := cmd.Flags().GetInt("overlap")

	docProcessor, _, _, err := initializeServices()
	if err != nil {
		logger.Fatal("Failed to initialize services", zap.Error(err))
	}

	req := &models.ProcessDocumentRequest{
		URL:        url,
		Title:      title,
		SourceType: sourceType,
		ChunkSize:  chunkSize,
		Overlap:    overlap,
	}

	response, err := docProcessor.ProcessDocument(cmd.Context(), req)
	if err != nil {
		logger.Fatal("Failed to process URL", zap.Error(err))
	}

	fmt.Printf("✅ URL processed successfully!\n")
	fmt.Printf("Document ID: %s\n", response.DocumentID)
	fmt.Printf("Chunks created: %d\n", response.ChunksCount)
	fmt.Printf("Time taken: %s\n", response.TimeTaken)
}

func processText(cmd *cobra.Command, args []string) {
	content := args[0]

	title, _ := cmd.Flags().GetString("title")
	source, _ := cmd.Flags().GetString("source")
	sourceType, _ := cmd.Flags().GetString("source-type")
	chunkSize, _ := cmd.Flags().GetInt("chunk-size")
	overlap, _ := cmd.Flags().GetInt("overlap")

	docProcessor, _, _, err := initializeServices()
	if err != nil {
		logger.Fatal("Failed to initialize services", zap.Error(err))
	}

	req := &models.ProcessDocumentRequest{
		Content:    content,
		Title:      title,
		Source:     source,
		SourceType: sourceType,
		ChunkSize:  chunkSize,
		Overlap:    overlap,
	}

	response, err := docProcessor.ProcessDocument(cmd.Context(), req)
	if err != nil {
		logger.Fatal("Failed to process text", zap.Error(err))
	}

	fmt.Printf("✅ Text processed successfully!\n")
	fmt.Printf("Document ID: %s\n", response.DocumentID)
	fmt.Printf("Chunks created: %d\n", response.ChunksCount)
	fmt.Printf("Time taken: %s\n", response.TimeTaken)
}

func searchDocuments(cmd *cobra.Command, args []string) {
	query := args[0]

	limit, _ := cmd.Flags().GetInt("limit")
	threshold, _ := cmd.Flags().GetFloat64("threshold")
	sourceType, _ := cmd.Flags().GetString("source-type")
	source, _ := cmd.Flags().GetString("source")

	_, searchEngine, _, err := initializeServices()
	if err != nil {
		logger.Fatal("Failed to initialize services", zap.Error(err))
	}

	filters := make(map[string]string)
	if sourceType != "" {
		filters["source_type"] = sourceType
	}
	if source != "" {
		filters["source"] = source
	}

	req := &models.SearchRequest{
		Query:     query,
		Limit:     limit,
		Threshold: threshold,
		Filters:   filters,
	}

	response, err := searchEngine.Search(cmd.Context(), req)
	if err != nil {
		logger.Fatal("Search failed", zap.Error(err))
	}

	fmt.Printf("🔍 Search Results for: %s\n", query)
	fmt.Printf("Found %d results (took %s)\n\n", response.Total, response.TimeTaken)

	for i, result := range response.Results {
		fmt.Printf("Result %d (Score: %.3f)\n", i+1, result.Score)
		fmt.Printf("Title: %s\n", result.Document.Title)
		fmt.Printf("Source: %s (%s)\n", result.Document.Source, result.Document.SourceType)
		fmt.Printf("Content: %s\n", truncateString(result.Document.Content, 200))
		if len(result.Highlights) > 0 {
			fmt.Printf("Highlights: %v\n", result.Highlights)
		}
		fmt.Println(strings.Repeat("-", 50))
	}
}

func askQuestion(cmd *cobra.Command, args []string) {
	question := args[0]

	maxTokens, _ := cmd.Flags().GetInt("max-tokens")
	temperature, _ := cmd.Flags().GetFloat64("temperature")

	_, _, qaEngine, err := initializeServices()
	if err != nil {
		logger.Fatal("Failed to initialize services", zap.Error(err))
	}

	req := &models.QARequest{
		Question:    question,
		MaxTokens:   maxTokens,
		Temperature: temperature,
	}

	response, err := qaEngine.Answer(cmd.Context(), req)
	if err != nil {
		logger.Fatal("Q&A failed", zap.Error(err))
	}

	fmt.Printf("❓ Question: %s\n\n", question)
	fmt.Printf("💡 Answer: %s\n\n", response.Answer)
	fmt.Printf("📊 Confidence: %.2f\n", response.Confidence)
	fmt.Printf("🔤 Tokens used: %d\n", response.TokensUsed)
	fmt.Printf("⏱️  Time taken: %s\n\n", response.TimeTaken)

	if len(response.Sources) > 0 {
		fmt.Printf("📚 Sources:\n")
		for i, source := range response.Sources {
			fmt.Printf("%d. %s (Score: %.3f)\n", i+1, source.Document.Title, source.Score)
			fmt.Printf("   %s\n", truncateString(source.Document.Content, 100))
		}
	}
}

func startServer(cmd *cobra.Command, args []string) {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		logger.Fatal("Failed to load config", zap.Error(err))
	}

	// Override config with command line flags
	if host, _ := cmd.Flags().GetString("host"); host != "" {
		cfg.Server.Host = host
	}
	if port, _ := cmd.Flags().GetInt("port"); port != 0 {
		cfg.Server.Port = port
	}

	docProcessor, searchEngine, qaEngine, err := initializeServices()
	if err != nil {
		logger.Fatal("Failed to initialize services", zap.Error(err))
	}

	// Import the api package here when needed
	fmt.Printf("🚀 Starting LLM Vector Search server...\n")
	fmt.Printf("Server will run on %s:%d\n", cfg.Server.Host, cfg.Server.Port)
	fmt.Printf("Use Ctrl+C to stop the server\n")

	// This would need the actual server implementation
	logger.Fatal("Server implementation not completed in CLI")
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}