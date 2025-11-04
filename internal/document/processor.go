package document

import (
	"context"
	"crypto/md5"
	"fmt"
	"io"
	"llm-vector-search/internal/openai"
	"llm-vector-search/internal/vector"
	"llm-vector-search/pkg/models"
	"llm-vector-search/pkg/utils"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ledongthuc/pdf"
	"go.uber.org/zap"
)

type Processor struct {
	openaiClient *openai.Client
	vectorStore  vector.VectorStore
	logger       *zap.Logger
}

func NewProcessor(openaiClient *openai.Client, vectorStore vector.VectorStore, logger *zap.Logger) *Processor {
	return &Processor{
		openaiClient: openaiClient,
		vectorStore:  vectorStore,
		logger:       logger,
	}
}

func (p *Processor) ProcessDocument(ctx context.Context, req *models.ProcessDocumentRequest) (*models.ProcessDocumentResponse, error) {
	startTime := time.Now()

	var content string
	var err error

	if req.Content != "" {
		content = req.Content
	} else if req.URL != "" {
		content, err = p.extractContentFromURL(req.URL)
		if err != nil {
			return nil, fmt.Errorf("failed to extract content from URL: %w", err)
		}
	} else if req.FilePath != "" {
		content, err = p.extractContentFromFile(req.FilePath)
		if err != nil {
			return nil, fmt.Errorf("failed to extract content from file: %w", err)
		}
	} else {
		return nil, fmt.Errorf("no content, URL, or file path provided")
	}

	content = utils.CleanText(content)
	if content == "" {
		return nil, fmt.Errorf("no content extracted")
	}

	chunkSize := req.ChunkSize
	if chunkSize <= 0 {
		chunkSize = 1000
	}

	overlap := req.Overlap
	if overlap < 0 {
		overlap = 100
	}

	chunks := utils.ChunkText(content, chunkSize, overlap)
	if len(chunks) == 0 {
		return nil, fmt.Errorf("no chunks created")
	}

	documentID := p.generateDocumentID(req)
	source := req.Source
	if source == "" {
		if req.URL != "" {
			source = req.URL
		} else if req.FilePath != "" {
			source = req.FilePath
		} else {
			source = "text_input"
		}
	}

	sourceType := req.SourceType
	if sourceType == "" {
		sourceType = p.detectSourceType(req)
	}

	title := req.Title
	if title == "" {
		title = p.generateTitle(content)
	}

	var documents []*models.Document
	for i, chunk := range chunks {
		embedding, err := p.openaiClient.CreateEmbedding(ctx, chunk)
		if err != nil {
			p.logger.Error("Failed to create embedding for chunk", zap.Error(err), zap.Int("chunk_index", i))
			return nil, fmt.Errorf("failed to create embedding for chunk %d: %w", i, err)
		}

		doc := &models.Document{
			ID:          fmt.Sprintf("%s_chunk_%d", documentID, i),
			Title:       title,
			Content:     chunk,
			Source:      source,
			SourceType:  sourceType,
			Metadata:    req.Metadata,
			Embedding:   embedding,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			ChunkIndex:  i,
			TotalChunks: len(chunks),
		}

		if doc.Metadata == nil {
			doc.Metadata = make(map[string]string)
		}
		doc.Metadata["original_document_id"] = documentID
		doc.Metadata["chunk_size"] = fmt.Sprintf("%d", chunkSize)
		doc.Metadata["overlap"] = fmt.Sprintf("%d", overlap)

		documents = append(documents, doc)
	}

	if err := p.vectorStore.StoreBatch(ctx, documents); err != nil {
		return nil, fmt.Errorf("failed to store documents: %w", err)
	}

	p.logger.Info("Document processed successfully",
		zap.String("document_id", documentID),
		zap.Int("chunks_count", len(chunks)),
		zap.String("source", source),
		zap.Duration("time_taken", time.Since(startTime)),
	)

	return &models.ProcessDocumentResponse{
		DocumentID:  documentID,
		ChunksCount: len(chunks),
		ProcessedAt: time.Now(),
		TimeTaken:   time.Since(startTime).String(),
	}, nil
}

func (p *Processor) generateDocumentID(req *models.ProcessDocumentRequest) string {
	var input string
	if req.URL != "" {
		input = req.URL
	} else if req.FilePath != "" {
		input = req.FilePath
	} else {
		input = req.Content
	}

	hash := md5.Sum([]byte(input + time.Now().Format("2006-01-02")))
	return fmt.Sprintf("doc_%x", hash)[:16]
}

func (p *Processor) detectSourceType(req *models.ProcessDocumentRequest) string {
	if req.URL != "" {
		return "web"
	} else if req.FilePath != "" {
		ext := strings.ToLower(filepath.Ext(req.FilePath))
		switch ext {
		case ".pdf":
			return "pdf"
		case ".txt":
			return "text"
		case ".md":
			return "markdown"
		case ".html", ".htm":
			return "html"
		default:
			return "file"
		}
	}
	return "text"
}

func (p *Processor) generateTitle(content string) string {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if len(line) > 10 && len(line) < 100 {
			return line
		}
	}

	if len(content) > 50 {
		return utils.TruncateText(content, 50)
	}
	return "Untitled Document"
}

func (p *Processor) extractContentFromURL(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP error: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	content := string(body)
	if strings.Contains(resp.Header.Get("Content-Type"), "text/html") {
		content = p.extractTextFromHTML(content)
	}

	return content, nil
}

func (p *Processor) extractContentFromFile(filePath string) (string, error) {
	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".pdf":
		return p.extractTextFromPDF(filePath)
	case ".txt", ".md":
		return p.extractTextFromTextFile(filePath)
	default:
		return p.extractTextFromTextFile(filePath)
	}
}

func (p *Processor) extractTextFromPDF(filePath string) (string, error) {
	file, reader, err := pdf.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open PDF: %w", err)
	}
	defer file.Close()

	var content strings.Builder
	numPages := reader.NumPage()

	for i := 1; i <= numPages; i++ {
		page := reader.Page(i)
		if page.V.IsNull() {
			continue
		}

		text, err := page.GetPlainText(nil)
		if err != nil {
			p.logger.Warn("Failed to extract text from PDF page", zap.Error(err), zap.Int("page", i))
			continue
		}

		content.WriteString(text)
		content.WriteString("\n")
	}

	return content.String(), nil
}

func (p *Processor) extractTextFromTextFile(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	return string(data), nil
}

func (p *Processor) extractTextFromHTML(html string) string {
	html = strings.ReplaceAll(html, "<br>", "\n")
	html = strings.ReplaceAll(html, "<br/>", "\n")
	html = strings.ReplaceAll(html, "<br />", "\n")
	html = strings.ReplaceAll(html, "</p>", "\n")
	html = strings.ReplaceAll(html, "</div>", "\n")
	html = strings.ReplaceAll(html, "</h1>", "\n")
	html = strings.ReplaceAll(html, "</h2>", "\n")
	html = strings.ReplaceAll(html, "</h3>", "\n")
	html = strings.ReplaceAll(html, "</h4>", "\n")
	html = strings.ReplaceAll(html, "</h5>", "\n")
	html = strings.ReplaceAll(html, "</h6>", "\n")

	var result strings.Builder
	inTag := false
	inScript := false
	inStyle := false

	i := 0
	for i < len(html) {
		if i+8 < len(html) && strings.ToLower(html[i:i+8]) == "<script>" {
			inScript = true
			i += 8
			continue
		}
		if i+9 < len(html) && strings.ToLower(html[i:i+9]) == "</script>" {
			inScript = false
			i += 9
			continue
		}
		if i+7 < len(html) && strings.ToLower(html[i:i+7]) == "<style>" {
			inStyle = true
			i += 7
			continue
		}
		if i+8 < len(html) && strings.ToLower(html[i:i+8]) == "</style>" {
			inStyle = false
			i += 8
			continue
		}

		if inScript || inStyle {
			i++
			continue
		}

		if html[i] == '<' {
			inTag = true
		} else if html[i] == '>' {
			inTag = false
		} else if !inTag {
			result.WriteByte(html[i])
		}
		i++
	}

	return result.String()
}