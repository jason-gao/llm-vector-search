package vector

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"llm-vector-search/internal/config"
	"llm-vector-search/pkg/models"
	"strings"
	"time"

	"github.com/lib/pq"
	"github.com/pgvector/pgvector-go"
	"go.uber.org/zap"
)

type PostgresVectorStore struct {
	db     *sql.DB
	logger *zap.Logger
	config *config.VectorConfig
}

func NewPostgresVectorStore(dbConfig *config.DatabaseConfig, vectorConfig *config.VectorConfig, logger *zap.Logger) (*PostgresVectorStore, error) {
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		dbConfig.Host, dbConfig.Port, dbConfig.User, dbConfig.Password, dbConfig.DBName, dbConfig.SSLMode)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	store := &PostgresVectorStore{
		db:     db,
		logger: logger,
		config: vectorConfig,
	}

	if err := store.createTables(); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return store, nil
}

func (p *PostgresVectorStore) createTables() error {
	query := `
	CREATE EXTENSION IF NOT EXISTS vector;

	CREATE TABLE IF NOT EXISTS documents (
		id VARCHAR PRIMARY KEY,
		title VARCHAR NOT NULL,
		content TEXT NOT NULL,
		source VARCHAR NOT NULL,
		source_type VARCHAR NOT NULL,
		metadata JSONB DEFAULT '{}',
		embedding vector(%d),
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		chunk_index INTEGER DEFAULT 0,
		total_chunks INTEGER DEFAULT 1
	);

	CREATE INDEX IF NOT EXISTS idx_documents_embedding ON documents USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100);
	CREATE INDEX IF NOT EXISTS idx_documents_source_type ON documents (source_type);
	CREATE INDEX IF NOT EXISTS idx_documents_source ON documents (source);
	CREATE INDEX IF NOT EXISTS idx_documents_created_at ON documents (created_at);
	`

	_, err := p.db.Exec(fmt.Sprintf(query, p.config.Dimension))
	return err
}

func (p *PostgresVectorStore) Store(ctx context.Context, doc *models.Document) error {
	if doc.CreatedAt.IsZero() {
		doc.CreatedAt = time.Now()
	}
	doc.UpdatedAt = time.Now()

	metadataJSON, err := json.Marshal(doc.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO documents (id, title, content, source, source_type, metadata, embedding, created_at, updated_at, chunk_index, total_chunks)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title,
			content = EXCLUDED.content,
			source = EXCLUDED.source,
			source_type = EXCLUDED.source_type,
			metadata = EXCLUDED.metadata,
			embedding = EXCLUDED.embedding,
			updated_at = EXCLUDED.updated_at,
			chunk_index = EXCLUDED.chunk_index,
			total_chunks = EXCLUDED.total_chunks
	`

	var embedding interface{}
	if len(doc.Embedding) > 0 {
		embedding = pgvector.NewVector(doc.Embedding)
	}

	_, err = p.db.ExecContext(ctx, query,
		doc.ID, doc.Title, doc.Content, doc.Source, doc.SourceType,
		metadataJSON, embedding, doc.CreatedAt, doc.UpdatedAt,
		doc.ChunkIndex, doc.TotalChunks)

	if err != nil {
		p.logger.Error("Failed to store document", zap.Error(err), zap.String("doc_id", doc.ID))
		return fmt.Errorf("failed to store document: %w", err)
	}

	return nil
}

func (p *PostgresVectorStore) StoreBatch(ctx context.Context, docs []*models.Document) error {
	if len(docs) == 0 {
		return nil
	}

	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	for _, doc := range docs {
		if err := p.storeInTx(ctx, tx, doc); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (p *PostgresVectorStore) storeInTx(ctx context.Context, tx *sql.Tx, doc *models.Document) error {
	if doc.CreatedAt.IsZero() {
		doc.CreatedAt = time.Now()
	}
	doc.UpdatedAt = time.Now()

	metadataJSON, err := json.Marshal(doc.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO documents (id, title, content, source, source_type, metadata, embedding, created_at, updated_at, chunk_index, total_chunks)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title,
			content = EXCLUDED.content,
			source = EXCLUDED.source,
			source_type = EXCLUDED.source_type,
			metadata = EXCLUDED.metadata,
			embedding = EXCLUDED.embedding,
			updated_at = EXCLUDED.updated_at,
			chunk_index = EXCLUDED.chunk_index,
			total_chunks = EXCLUDED.total_chunks
	`

	var embedding interface{}
	if len(doc.Embedding) > 0 {
		embedding = pgvector.NewVector(doc.Embedding)
	}

	_, err = tx.ExecContext(ctx, query,
		doc.ID, doc.Title, doc.Content, doc.Source, doc.SourceType,
		metadataJSON, embedding, doc.CreatedAt, doc.UpdatedAt,
		doc.ChunkIndex, doc.TotalChunks)

	return err
}

func (p *PostgresVectorStore) Search(ctx context.Context, embedding []float32, limit int, threshold float64, filters map[string]string) ([]models.SearchResult, error) {
	if len(embedding) == 0 {
		return nil, fmt.Errorf("embedding cannot be empty")
	}

	queryParts := []string{
		"SELECT id, title, content, source, source_type, metadata, created_at, updated_at, chunk_index, total_chunks,",
		"1 - (embedding <=> $1) as similarity",
		"FROM documents",
		"WHERE embedding IS NOT NULL",
	}
	args := []interface{}{pgvector.NewVector(embedding)}
	argIndex := 2

	if threshold > 0 {
		queryParts = append(queryParts, fmt.Sprintf("AND 1 - (embedding <=> $1) >= $%d", argIndex))
		args = append(args, threshold)
		argIndex++
	}

	for key, value := range filters {
		if key == "source_type" {
			queryParts = append(queryParts, fmt.Sprintf("AND source_type = $%d", argIndex))
			args = append(args, value)
			argIndex++
		} else if key == "source" {
			queryParts = append(queryParts, fmt.Sprintf("AND source = $%d", argIndex))
			args = append(args, value)
			argIndex++
		} else {
			queryParts = append(queryParts, fmt.Sprintf("AND metadata->>'%s' = $%d", key, argIndex))
			args = append(args, value)
			argIndex++
		}
	}

	queryParts = append(queryParts, "ORDER BY embedding <=> $1")
	if limit > 0 {
		queryParts = append(queryParts, fmt.Sprintf("LIMIT %d", limit))
	}

	query := strings.Join(queryParts, " ")

	rows, err := p.db.QueryContext(ctx, query, args...)
	if err != nil {
		p.logger.Error("Failed to search documents", zap.Error(err))
		return nil, fmt.Errorf("failed to search documents: %w", err)
	}
	defer rows.Close()

	var results []models.SearchResult
	for rows.Next() {
		var doc models.Document
		var metadataJSON []byte
		var similarity float64

		err := rows.Scan(
			&doc.ID, &doc.Title, &doc.Content, &doc.Source, &doc.SourceType,
			&metadataJSON, &doc.CreatedAt, &doc.UpdatedAt,
			&doc.ChunkIndex, &doc.TotalChunks, &similarity,
		)
		if err != nil {
			p.logger.Error("Failed to scan search result", zap.Error(err))
			continue
		}

		if err := json.Unmarshal(metadataJSON, &doc.Metadata); err != nil {
			p.logger.Warn("Failed to unmarshal metadata", zap.Error(err), zap.String("doc_id", doc.ID))
			doc.Metadata = make(map[string]string)
		}

		results = append(results, models.SearchResult{
			Document: doc,
			Score:    similarity,
		})
	}

	return results, nil
}

func (p *PostgresVectorStore) Delete(ctx context.Context, id string) error {
	query := "DELETE FROM documents WHERE id = $1"
	result, err := p.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("document not found")
	}

	return nil
}

func (p *PostgresVectorStore) Update(ctx context.Context, doc *models.Document) error {
	return p.Store(ctx, doc)
}

func (p *PostgresVectorStore) GetByID(ctx context.Context, id string) (*models.Document, error) {
	query := `
		SELECT id, title, content, source, source_type, metadata, created_at, updated_at, chunk_index, total_chunks
		FROM documents
		WHERE id = $1
	`

	var doc models.Document
	var metadataJSON []byte

	err := p.db.QueryRowContext(ctx, query, id).Scan(
		&doc.ID, &doc.Title, &doc.Content, &doc.Source, &doc.SourceType,
		&metadataJSON, &doc.CreatedAt, &doc.UpdatedAt,
		&doc.ChunkIndex, &doc.TotalChunks,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("document not found")
		}
		return nil, fmt.Errorf("failed to get document: %w", err)
	}

	if err := json.Unmarshal(metadataJSON, &doc.Metadata); err != nil {
		p.logger.Warn("Failed to unmarshal metadata", zap.Error(err), zap.String("doc_id", doc.ID))
		doc.Metadata = make(map[string]string)
	}

	return &doc, nil
}

func (p *PostgresVectorStore) Close() error {
	return p.db.Close()
}