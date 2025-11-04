#!/bin/bash

# LLM Vector Search Example Usage Script

set -e

echo "🚀 LLM Vector Search Example Usage"
echo "=================================="

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21+ first."
    exit 1
fi

# Check if required environment variables are set
if [ -z "$OPENAI_API_KEY" ]; then
    echo "❌ OPENAI_API_KEY environment variable is not set."
    echo "Please set it with: export OPENAI_API_KEY=your_key_here"
    exit 1
fi

echo "✅ Environment check passed"

# Build the application
echo "🔨 Building the application..."
go build -o bin/llm-vector-search cmd/main.go
go build -o bin/server cmd/server/main.go

echo "✅ Build completed"

# Create sample documents
echo "📄 Creating sample documents..."

# Sample text document
cat > sample_doc.txt << 'EOF'
# Artificial Intelligence Overview

Artificial Intelligence (AI) is a branch of computer science that aims to create intelligent machines that work and react like humans. AI has become an essential part of the technology industry.

## Machine Learning

Machine Learning is a subset of AI that provides systems the ability to automatically learn and improve from experience without being explicitly programmed. It focuses on the development of computer programs that can access data and use it to learn for themselves.

## Deep Learning

Deep Learning is a subset of machine learning that makes the computation of multi-layer neural networks feasible. It is inspired by the human brain's neural network structure.

## Applications

AI is used in various applications including:
- Natural Language Processing
- Computer Vision
- Robotics
- Expert Systems
- Speech Recognition
EOF

# Another sample document
cat > sample_doc2.txt << 'EOF'
# Programming Languages Guide

Programming languages are formal languages comprising a set of instructions that produce various kinds of output. They are used in computer programming to implement algorithms.

## Popular Languages

### Python
Python is a high-level, interpreted programming language with dynamic semantics. Its high-level built-in data structures make it attractive for rapid application development.

### JavaScript
JavaScript is a versatile programming language that enables interactive web pages and is an essential part of web applications.

### Go
Go is an open-source programming language that makes it easy to build simple, reliable, and efficient software.

## Choosing a Language

The choice of programming language depends on:
- Project requirements
- Performance needs
- Development speed
- Team expertise
EOF

echo "✅ Sample documents created"

# Process the documents
echo "🔄 Processing documents..."
./bin/llm-vector-search process file sample_doc.txt --title "AI Overview" --source-type "educational"
./bin/llm-vector-search process file sample_doc2.txt --title "Programming Languages" --source-type "educational"

echo "✅ Documents processed and indexed"

# Perform searches
echo "🔍 Performing searches..."

echo ""
echo "Search 1: Looking for 'machine learning'"
./bin/llm-vector-search search "machine learning" --limit 3

echo ""
echo "Search 2: Looking for 'programming languages'"
./bin/llm-vector-search search "programming languages" --limit 3

echo ""
echo "Search 3: Looking for 'neural networks'"
./bin/llm-vector-search search "neural networks" --limit 2

# Ask questions
echo ""
echo "🤖 Asking questions..."

echo ""
echo "Question 1: What is artificial intelligence?"
./bin/llm-vector-search qa "What is artificial intelligence?"

echo ""
echo "Question 2: What are some popular programming languages?"
./bin/llm-vector-search qa "What are some popular programming languages and their characteristics?"

echo ""
echo "Question 3: What is the difference between AI and machine learning?"
./bin/llm-vector-search qa "What is the difference between artificial intelligence and machine learning?"

# Clean up
echo ""
echo "🧹 Cleaning up..."
rm -f sample_doc.txt sample_doc2.txt

echo ""
echo "✅ Example completed successfully!"
echo ""
echo "Next steps:"
echo "1. Start the server: ./bin/server"
echo "2. Try the REST API endpoints"
echo "3. Process your own documents"
echo "4. Explore the configuration options"