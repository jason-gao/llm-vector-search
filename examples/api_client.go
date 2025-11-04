package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"llm-vector-search/pkg/models"
	"net/http"
	"time"
)

const baseURL = "http://localhost:8080/api/v1"

func main() {
	fmt.Println("🚀 LLM Vector Search API Example")
	fmt.Println("================================")

	// Wait for server to be ready
	if !waitForServer() {
		fmt.Println("❌ Server is not running on localhost:8080")
		fmt.Println("Please start the server first: go run cmd/server/main.go")
		return
	}

	fmt.Println("✅ Server is ready")

	// Example 1: Process a document
	fmt.Println("\n📄 Example 1: Processing a document")
	processDocumentExample()

	// Example 2: Search documents
	fmt.Println("\n🔍 Example 2: Searching documents")
	searchExample()

	// Example 3: Q&A
	fmt.Println("\n🤖 Example 3: Question & Answer")
	qaExample()

	fmt.Println("\n✅ API examples completed!")
}

func waitForServer() bool {
	client := &http.Client{Timeout: 5 * time.Second}
	for i := 0; i < 10; i++ {
		resp, err := client.Get("http://localhost:8080/health")
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			return true
		}
		time.Sleep(1 * time.Second)
	}
	return false
}

func processDocumentExample() {
	req := models.ProcessDocumentRequest{
		Content:    "Golang is a programming language developed by Google. It is known for its simplicity, efficiency, and strong concurrency support. Go is widely used for building web services, APIs, and distributed systems.",
		Title:      "Introduction to Go Programming",
		Source:     "api_example",
		SourceType: "educational",
		ChunkSize:  500,
		Overlap:    50,
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		fmt.Printf("❌ Error marshaling request: %v\n", err)
		return
	}

	resp, err := http.Post(baseURL+"/documents", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("❌ Error sending request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("❌ Error reading response: %v\n", err)
		return
	}

	if resp.StatusCode != 200 {
		fmt.Printf("❌ Error response: %s\n", string(body))
		return
	}

	var response models.ProcessDocumentResponse
	if err := json.Unmarshal(body, &response); err != nil {
		fmt.Printf("❌ Error unmarshaling response: %v\n", err)
		return
	}

	fmt.Printf("✅ Document processed successfully!\n")
	fmt.Printf("   Document ID: %s\n", response.DocumentID)
	fmt.Printf("   Chunks: %d\n", response.ChunksCount)
	fmt.Printf("   Time taken: %s\n", response.TimeTaken)
}

func searchExample() {
	req := models.SearchRequest{
		Query:     "Go programming language",
		Limit:     5,
		Threshold: 0.5,
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		fmt.Printf("❌ Error marshaling request: %v\n", err)
		return
	}

	resp, err := http.Post(baseURL+"/search", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("❌ Error sending request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("❌ Error reading response: %v\n", err)
		return
	}

	if resp.StatusCode != 200 {
		fmt.Printf("❌ Error response: %s\n", string(body))
		return
	}

	var response models.SearchResponse
	if err := json.Unmarshal(body, &response); err != nil {
		fmt.Printf("❌ Error unmarshaling response: %v\n", err)
		return
	}

	fmt.Printf("✅ Search completed!\n")
	fmt.Printf("   Query: %s\n", response.Query)
	fmt.Printf("   Results: %d\n", response.Total)
	fmt.Printf("   Time taken: %s\n", response.TimeTaken)

	for i, result := range response.Results {
		fmt.Printf("   Result %d (Score: %.3f): %s\n", i+1, result.Score, truncate(result.Document.Content, 100))
	}
}

func qaExample() {
	req := models.QARequest{
		Question:    "What is Go programming language known for?",
		MaxTokens:   300,
		Temperature: 0.7,
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		fmt.Printf("❌ Error marshaling request: %v\n", err)
		return
	}

	resp, err := http.Post(baseURL+"/qa", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("❌ Error sending request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("❌ Error reading response: %v\n", err)
		return
	}

	if resp.StatusCode != 200 {
		fmt.Printf("❌ Error response: %s\n", string(body))
		return
	}

	var response models.QAResponse
	if err := json.Unmarshal(body, &response); err != nil {
		fmt.Printf("❌ Error unmarshaling response: %v\n", err)
		return
	}

	fmt.Printf("✅ Q&A completed!\n")
	fmt.Printf("   Question: %s\n", response.Question)
	fmt.Printf("   Answer: %s\n", response.Answer)
	fmt.Printf("   Confidence: %.2f\n", response.Confidence)
	fmt.Printf("   Tokens used: %d\n", response.TokensUsed)
	fmt.Printf("   Time taken: %s\n", response.TimeTaken)
	fmt.Printf("   Sources: %d\n", len(response.Sources))
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}