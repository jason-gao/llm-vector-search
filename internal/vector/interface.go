package vector

import (
	"context"
	"llm-vector-search/pkg/models"
)

type VectorStore interface {
	Store(ctx context.Context, doc *models.Document) error
	StoreBatch(ctx context.Context, docs []*models.Document) error
	Search(ctx context.Context, embedding []float32, limit int, threshold float64, filters map[string]string) ([]models.SearchResult, error)
	Delete(ctx context.Context, id string) error
	Update(ctx context.Context, doc *models.Document) error
	GetByID(ctx context.Context, id string) (*models.Document, error)
	Close() error
}