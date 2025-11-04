package vector

import (
	"context"
	"fmt"
	"llm-vector-search/internal/config"
	"llm-vector-search/pkg/models"

	"github.com/weaviate/weaviate-go-client/v4/weaviate"
	"github.com/weaviate/weaviate-go-client/v4/weaviate/graphql"
	"go.uber.org/zap"
)

type WeaviateVectorStore struct {
	client *weaviate.Client
	logger *zap.Logger
	config *config.VectorConfig
}

func NewWeaviateVectorStore(cfg *config.VectorConfig, logger *zap.Logger) (*WeaviateVectorStore, error) {
	config := weaviate.Config{
		Host:   fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Scheme: "http",
	}

	client, err := weaviate.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Weaviate client: %w", err)
	}

	store := &WeaviateVectorStore{
		client: client,
		logger: logger,
		config: cfg,
	}

	if err := store.createSchema(); err != nil {
		return nil, fmt.Errorf("failed to create schema: %w", err)
	}

	return store, nil
}

func (w *WeaviateVectorStore) createSchema() error {
	exists, err := w.client.Schema().ClassExistenceChecker().WithClassName("Document").Do(context.Background())
	if err != nil {
		return fmt.Errorf("failed to check class existence: %w", err)
	}

	if exists {
		return nil
	}

	classObj := &models.Class{
		Class: "Document",
		Properties: []*models.Property{
			{
				Name:         "title",
				DataType:     []string{"text"},
				Description:  "Title of the document",
			},
			{
				Name:         "content",
				DataType:     []string{"text"},
				Description:  "Content of the document",
			},
			{
				Name:         "source",
				DataType:     []string{"text"},
				Description:  "Source of the document",
			},
			{
				Name:         "sourceType",
				DataType:     []string{"text"},
				Description:  "Type of the source",
			},
			{
				Name:         "chunkIndex",
				DataType:     []string{"int"},
				Description:  "Index of the chunk",
			},
			{
				Name:         "totalChunks",
				DataType:     []string{"int"},
				Description:  "Total number of chunks",
			},
		},
		Vectorizer: "none",
	}

	err = w.client.Schema().ClassCreator().WithClass(classObj).Do(context.Background())
	if err != nil {
		return fmt.Errorf("failed to create class: %w", err)
	}

	return nil
}

func (w *WeaviateVectorStore) Store(ctx context.Context, doc *models.Document) error {
	properties := map[string]interface{}{
		"title":       doc.Title,
		"content":     doc.Content,
		"source":      doc.Source,
		"sourceType":  doc.SourceType,
		"chunkIndex":  doc.ChunkIndex,
		"totalChunks": doc.TotalChunks,
	}

	for key, value := range doc.Metadata {
		properties[key] = value
	}

	creator := w.client.Data().Creator().
		WithClassName("Document").
		WithID(doc.ID).
		WithProperties(properties)

	if len(doc.Embedding) > 0 {
		vector := make([]float32, len(doc.Embedding))
		copy(vector, doc.Embedding)
		creator = creator.WithVector(vector)
	}

	_, err := creator.Do(ctx)
	if err != nil {
		w.logger.Error("Failed to store document in Weaviate", zap.Error(err), zap.String("doc_id", doc.ID))
		return fmt.Errorf("failed to store document: %w", err)
	}

	return nil
}

func (w *WeaviateVectorStore) StoreBatch(ctx context.Context, docs []*models.Document) error {
	if len(docs) == 0 {
		return nil
	}

	batcher := w.client.Batch().ObjectsBatcher()

	for _, doc := range docs {
		properties := map[string]interface{}{
			"title":       doc.Title,
			"content":     doc.Content,
			"source":      doc.Source,
			"sourceType":  doc.SourceType,
			"chunkIndex":  doc.ChunkIndex,
			"totalChunks": doc.TotalChunks,
		}

		for key, value := range doc.Metadata {
			properties[key] = value
		}

		obj := &models.Object{
			Class:      "Document",
			ID:         doc.ID,
			Properties: properties,
		}

		if len(doc.Embedding) > 0 {
			vector := make([]float32, len(doc.Embedding))
			copy(vector, doc.Embedding)
			obj.Vector = vector
		}

		batcher = batcher.WithObjects(obj)
	}

	_, err := batcher.Do(ctx)
	if err != nil {
		w.logger.Error("Failed to store batch documents in Weaviate", zap.Error(err), zap.Int("docs_count", len(docs)))
		return fmt.Errorf("failed to store batch documents: %w", err)
	}

	return nil
}

func (w *WeaviateVectorStore) Search(ctx context.Context, embedding []float32, limit int, threshold float64, filters map[string]string) ([]models.SearchResult, error) {
	if len(embedding) == 0 {
		return nil, fmt.Errorf("embedding cannot be empty")
	}

	vector := make([]float32, len(embedding))
	copy(vector, embedding)

	nearVector := w.client.GraphQL().NearVectorArgBuilder().
		WithVector(vector)

	if threshold > 0 {
		nearVector = nearVector.WithCertainty(float32(threshold))
	}

	query := w.client.GraphQL().Get().
		WithClassName("Document").
		WithFields(graphql.Field{Name: "title"}, graphql.Field{Name: "content"}, graphql.Field{Name: "source"}, graphql.Field{Name: "sourceType"}, graphql.Field{Name: "chunkIndex"}, graphql.Field{Name: "totalChunks"}, graphql.Field{Name: "_additional", Fields: []graphql.Field{{Name: "id"}, {Name: "certainty"}}}).
		WithNearVector(nearVector)

	if limit > 0 {
		query = query.WithLimit(limit)
	}

	result, err := query.Do(ctx)
	if err != nil {
		w.logger.Error("Failed to search documents in Weaviate", zap.Error(err))
		return nil, fmt.Errorf("failed to search documents: %w", err)
	}

	var results []models.SearchResult
	if result.Data != nil {
		if documents, ok := result.Data["Get"].(map[string]interface{})["Document"].([]interface{}); ok {
			for _, item := range documents {
				if docMap, ok := item.(map[string]interface{}); ok {
					doc := models.Document{}

					if id, ok := docMap["_additional"].(map[string]interface{})["id"].(string); ok {
						doc.ID = id
					}

					if title, ok := docMap["title"].(string); ok {
						doc.Title = title
					}

					if content, ok := docMap["content"].(string); ok {
						doc.Content = content
					}

					if source, ok := docMap["source"].(string); ok {
						doc.Source = source
					}

					if sourceType, ok := docMap["sourceType"].(string); ok {
						doc.SourceType = sourceType
					}

					if chunkIndex, ok := docMap["chunkIndex"].(float64); ok {
						doc.ChunkIndex = int(chunkIndex)
					}

					if totalChunks, ok := docMap["totalChunks"].(float64); ok {
						doc.TotalChunks = int(totalChunks)
					}

					var score float64
					if certainty, ok := docMap["_additional"].(map[string]interface{})["certainty"].(float64); ok {
						score = certainty
					}

					results = append(results, models.SearchResult{
						Document: doc,
						Score:    score,
					})
				}
			}
		}
	}

	return results, nil
}

func (w *WeaviateVectorStore) Delete(ctx context.Context, id string) error {
	err := w.client.Data().Deleter().
		WithClassName("Document").
		WithID(id).
		Do(ctx)

	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}

	return nil
}

func (w *WeaviateVectorStore) Update(ctx context.Context, doc *models.Document) error {
	return w.Store(ctx, doc)
}

func (w *WeaviateVectorStore) GetByID(ctx context.Context, id string) (*models.Document, error) {
	result, err := w.client.Data().ObjectsGetter().
		WithClassName("Document").
		WithID(id).
		Do(ctx)

	if err != nil {
		return nil, fmt.Errorf("failed to get document: %w", err)
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("document not found")
	}

	obj := result[0]
	doc := &models.Document{
		ID:       obj.ID.String(),
		Metadata: make(map[string]string),
	}

	if properties, ok := obj.Properties.(map[string]interface{}); ok {
		if title, ok := properties["title"].(string); ok {
			doc.Title = title
		}
		if content, ok := properties["content"].(string); ok {
			doc.Content = content
		}
		if source, ok := properties["source"].(string); ok {
			doc.Source = source
		}
		if sourceType, ok := properties["sourceType"].(string); ok {
			doc.SourceType = sourceType
		}
		if chunkIndex, ok := properties["chunkIndex"].(float64); ok {
			doc.ChunkIndex = int(chunkIndex)
		}
		if totalChunks, ok := properties["totalChunks"].(float64); ok {
			doc.TotalChunks = int(totalChunks)
		}
	}

	return doc, nil
}

func (w *WeaviateVectorStore) Close() error {
	return nil
}