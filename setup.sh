#!/bin/bash

# Quick setup script for LLM Vector Search

set -e

echo "🚀 LLM Vector Search Quick Setup"
echo "================================"

# Check prerequisites
echo "🔍 Checking prerequisites..."

# Check Go
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21+"
    exit 1
fi

echo "✅ Go is installed: $(go version)"

# Check Docker (optional)
if command -v docker &> /dev/null; then
    echo "✅ Docker is available: $(docker --version)"
    DOCKER_AVAILABLE=true
else
    echo "⚠️  Docker not found (optional for database setup)"
    DOCKER_AVAILABLE=false
fi

# Setup environment
echo ""
echo "⚙️  Setting up environment..."

if [ ! -f .env ]; then
    cp .env.example .env
    echo "📝 Created .env file from template"
    echo "❗ Please edit .env and add your OPENAI_API_KEY"
else
    echo "✅ .env file already exists"
fi

# Check for API key
if [ -z "$OPENAI_API_KEY" ] && ! grep -q "^OPENAI_API_KEY=sk-" .env 2>/dev/null; then
    echo ""
    echo "⚠️  OPENAI_API_KEY not found in environment or .env file"
    echo "Please set your OpenAI API key:"
    echo "1. Edit .env file and set OPENAI_API_KEY=your_key_here"
    echo "2. Or export OPENAI_API_KEY=your_key_here"
fi

# Install dependencies
echo ""
echo "📦 Installing Go dependencies..."
go mod tidy

# Build applications
echo ""
echo "🔨 Building applications..."
mkdir -p bin
go build -o bin/llm-vector-search cmd/main.go
go build -o bin/server cmd/server/main.go

echo "✅ Applications built successfully"

# Database setup options
echo ""
echo "💾 Database Setup Options:"
echo "1. PostgreSQL with pgvector (recommended)"
echo "2. Weaviate"
echo "3. Skip database setup"

if [ "$DOCKER_AVAILABLE" = true ]; then
    echo ""
    echo "🐳 Docker Setup Options:"
    echo "A. Start PostgreSQL with Docker"
    echo "B. Start Weaviate with Docker"
    echo "C. Start both with docker-compose"

    echo ""
    read -p "Choose an option (1/2/3/A/B/C): " choice

    case $choice in
        A|a)
            echo "🐳 Starting PostgreSQL with Docker..."
            docker run -d \
                --name postgres-vector \
                -e POSTGRES_DB=vectordb \
                -e POSTGRES_USER=postgres \
                -e POSTGRES_PASSWORD=password \
                -p 5432:5432 \
                -v $(pwd)/init.sql:/docker-entrypoint-initdb.d/init.sql \
                pgvector/pgvector:pg15

            echo "⏳ Waiting for PostgreSQL to start..."
            sleep 10
            echo "✅ PostgreSQL is running on localhost:5432"
            ;;
        B|b)
            echo "🐳 Starting Weaviate with Docker..."
            docker run -d \
                --name weaviate \
                -p 8080:8080 \
                -e QUERY_DEFAULTS_LIMIT=25 \
                -e AUTHENTICATION_ANONYMOUS_ACCESS_ENABLED=true \
                semitechnologies/weaviate:latest

            echo "⏳ Waiting for Weaviate to start..."
            sleep 15
            echo "✅ Weaviate is running on localhost:8080"
            ;;
        C|c)
            echo "🐳 Starting services with docker-compose..."
            docker-compose up -d postgres weaviate
            echo "⏳ Waiting for services to start..."
            sleep 20
            echo "✅ Services are running"
            ;;
        1)
            echo "📝 PostgreSQL setup instructions:"
            echo "1. Install PostgreSQL 12+"
            echo "2. Install pgvector extension"
            echo "3. Create database: CREATE DATABASE vectordb;"
            echo "4. Run: psql -d vectordb -f init.sql"
            ;;
        2)
            echo "📝 Weaviate setup instructions:"
            echo "1. Download and start Weaviate"
            echo "2. Or use Docker: docker run -d -p 8080:8080 semitechnologies/weaviate:latest"
            ;;
        3)
            echo "⏭️  Skipping database setup"
            ;;
        *)
            echo "Invalid choice, skipping database setup"
            ;;
    esac
else
    read -p "Choose an option (1/2/3): " choice

    case $choice in
        1)
            echo "📝 PostgreSQL setup instructions:"
            echo "1. Install PostgreSQL 12+"
            echo "2. Install pgvector extension"
            echo "3. Create database: CREATE DATABASE vectordb;"
            echo "4. Run: psql -d vectordb -f init.sql"
            ;;
        2)
            echo "📝 Weaviate setup instructions:"
            echo "1. Download and start Weaviate"
            echo "2. Or use Docker: docker run -d -p 8080:8080 semitechnologies/weaviate:latest"
            ;;
        3)
            echo "⏭️  Skipping database setup"
            ;;
        *)
            echo "Invalid choice, skipping database setup"
            ;;
    esac
fi

echo ""
echo "✅ Setup completed!"
echo ""
echo "🎯 Next Steps:"
echo "1. Make sure your OPENAI_API_KEY is set in .env"
echo "2. Start the server: ./bin/server"
echo "3. Or use the CLI: ./bin/llm-vector-search --help"
echo "4. Try the examples: chmod +x examples/basic_usage.sh && ./examples/basic_usage.sh"
echo ""
echo "📚 Documentation:"
echo "- README.md for detailed instructions"
echo "- examples/ directory for usage examples"
echo "- API documentation at http://localhost:8080/health when server is running"