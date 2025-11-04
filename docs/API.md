# API Reference

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication
Currently, no authentication is required. In production, implement proper API key or JWT authentication.

## Common Response Format

### Success Response
```json
{
  "data": {},
  "status": "success"
}
```

### Error Response
```json
{
  "error": "Error message",
  "status": "error"
}
```

## Endpoints

### Health Check

#### GET /health
Check if the service is running.

**Response:**
```json
{
  "status": "healthy",
  "service": "llm-vector-search",
  "version": "1.0.0"
}
```

---

### Document Processing

#### POST /api/v1/documents
Process a new document and store it in the vector database.

**Request Body:**
```json
{
  "content": "Document content as text",
  "url": "https://example.com/document",
  "file_path": "/path/to/file.pdf",
  "title": "Document Title",
  "source": "source_identifier",
  "source_type": "pdf|text|web|markdown",
  "metadata": {
    "author": "John Doe",
    "category": "technical"
  },
  "chunk_size": 1000,
  "overlap": 100
}
```

**Note:** Provide either `content`, `url`, or `file_path`.

**Response:**
```json
{
  "document_id": "doc_abc123",
  "chunks_count": 5,
  "processed_at": "2024-01-01T12:00:00Z",
  "time_taken": "2.5s"
}
```

#### GET /api/v1/documents/:id
Get a document by ID (Not yet implemented).

#### DELETE /api/v1/documents/:id
Delete a document by ID (Not yet implemented).

---

### Search

#### GET /api/v1/search
Search documents using query parameters.

**Query Parameters:**
- `q` (required): Search query
- `limit` (optional): Maximum results (default: 10, max: 100)
- `threshold` (optional): Similarity threshold 0-1 (default: 0.5)
- `source_type` (optional): Filter by source type
- `source` (optional): Filter by source

**Example:**
```
GET /api/v1/search?q=machine%20learning&limit=5&threshold=0.7
```

#### POST /api/v1/search
Search documents using JSON body.

**Request Body:**
```json
{
  "query": "machine learning algorithms",
  "limit": 10,
  "threshold": 0.6,
  "filters": {
    "source_type": "scientific_paper",
    "author": "John Doe"
  },
  "source_types": ["pdf", "text"]
}
```

**Response:**
```json
{
  "query": "machine learning algorithms",
  "results": [
    {
      "document": {
        "id": "doc_123",
        "title": "ML Fundamentals",
        "content": "Machine learning is...",
        "source": "ml_book.pdf",
        "source_type": "pdf",
        "metadata": {
          "author": "John Doe"
        },
        "created_at": "2024-01-01T12:00:00Z",
        "chunk_index": 0,
        "total_chunks": 5
      },
      "score": 0.85,
      "highlights": [
        "**Machine learning** algorithms are..."
      ]
    }
  ],
  "total": 1,
  "time_taken": "150ms"
}
```

#### GET /api/v1/documents/:id/similar
Find documents similar to a specific document.

**Query Parameters:**
- `limit` (optional): Maximum results (default: 10)

**Response:**
```json
{
  "document_id": "doc_123",
  "results": [
    {
      "document": { /* document object */ },
      "score": 0.92
    }
  ],
  "total": 5
}
```

---

### Question & Answer

#### POST /api/v1/qa
Ask a question and get an AI-generated answer based on the knowledge base.

**Request Body:**
```json
{
  "question": "What is machine learning?",
  "context": ["Optional predefined context"],
  "max_tokens": 500,
  "temperature": 0.7,
  "filters": {
    "source_type": "educational"
  }
}
```

**Response:**
```json
{
  "question": "What is machine learning?",
  "answer": "Machine learning is a subset of artificial intelligence...",
  "sources": [
    {
      "document": { /* document object */ },
      "score": 0.88
    }
  ],
  "confidence": 0.92,
  "tokens_used": 245,
  "time_taken": "3.2s"
}
```

#### POST /api/v1/qa/followup
Generate follow-up questions based on a Q&A exchange.

**Request Body:**
```json
{
  "question": "What is machine learning?",
  "answer": "Machine learning is a subset of AI..."
}
```

**Response:**
```json
{
  "follow_up_questions": [
    "What are the main types of machine learning?",
    "How does machine learning differ from traditional programming?",
    "What are some real-world applications of machine learning?"
  ]
}
```

---

### Embeddings

#### POST /api/v1/embeddings
Create embeddings for text (Not yet implemented).

**Request Body:**
```json
{
  "text": "Text to create embeddings for"
}
```

## Error Codes

| Status Code | Description |
|-------------|-------------|
| 200 | Success |
| 400 | Bad Request - Invalid input |
| 404 | Not Found - Resource doesn't exist |
| 500 | Internal Server Error |
| 501 | Not Implemented |

## Rate Limiting

Currently no rate limiting is implemented. In production, consider implementing:
- Request rate limiting per IP
- Token bucket algorithm
- API key based quotas

## Examples

### cURL Examples

**Process a document:**
```bash
curl -X POST http://localhost:8080/api/v1/documents \
  -H "Content-Type: application/json" \
  -d '{
    "content": "Go is a programming language developed by Google.",
    "title": "Go Programming",
    "source_type": "text"
  }'
```

**Search documents:**
```bash
curl -X GET "http://localhost:8080/api/v1/search?q=programming&limit=5"
```

**Ask a question:**
```bash
curl -X POST http://localhost:8080/api/v1/qa \
  -H "Content-Type: application/json" \
  -d '{
    "question": "What is Go programming language?",
    "max_tokens": 300
  }'
```

### JavaScript Examples

**Using fetch API:**
```javascript
// Process document
const processDocument = async () => {
  const response = await fetch('http://localhost:8080/api/v1/documents', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      content: 'Document content here',
      title: 'My Document',
      source_type: 'text'
    })
  });

  const result = await response.json();
  console.log(result);
};

// Search documents
const searchDocuments = async (query) => {
  const response = await fetch(`http://localhost:8080/api/v1/search?q=${encodeURIComponent(query)}`);
  const results = await response.json();
  console.log(results);
};

// Ask question
const askQuestion = async (question) => {
  const response = await fetch('http://localhost:8080/api/v1/qa', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      question: question,
      max_tokens: 500
    })
  });

  const answer = await response.json();
  console.log(answer);
};
```

### Python Examples

**Using requests library:**
```python
import requests
import json

base_url = "http://localhost:8080/api/v1"

# Process document
def process_document(content, title, source_type="text"):
    response = requests.post(f"{base_url}/documents", json={
        "content": content,
        "title": title,
        "source_type": source_type
    })
    return response.json()

# Search documents
def search_documents(query, limit=10):
    params = {"q": query, "limit": limit}
    response = requests.get(f"{base_url}/search", params=params)
    return response.json()

# Ask question
def ask_question(question, max_tokens=500):
    response = requests.post(f"{base_url}/qa", json={
        "question": question,
        "max_tokens": max_tokens
    })
    return response.json()

# Example usage
if __name__ == "__main__":
    # Process a document
    doc_result = process_document(
        "Python is a high-level programming language.",
        "Python Overview"
    )
    print("Document processed:", doc_result)

    # Search for documents
    search_result = search_documents("Python programming")
    print("Search results:", search_result)

    # Ask a question
    qa_result = ask_question("What is Python?")
    print("Answer:", qa_result)
```