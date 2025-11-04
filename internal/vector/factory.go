package vector

import (
	"fmt"
	"llm-vector-search/internal/config"

	"go.uber.org/zap"
)

func NewVectorStore(vectorConfig *config.VectorConfig, dbConfig *config.DatabaseConfig, logger *zap.Logger) (VectorStore, error) {
	switch vectorConfig.Provider {
	case "postgres", "pgvector":
		return NewPostgresVectorStore(dbConfig, vectorConfig, logger)
	case "weaviate":
		return NewWeaviateVectorStore(vectorConfig, logger)
	default:
		return nil, fmt.Errorf("unsupported vector store provider: %s", vectorConfig.Provider)
	}
}