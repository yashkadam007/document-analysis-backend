# Document Intelligence Backend

A Go-based backend service that implements RAG (Retrieval Augmented Generation) for document Q&A. Upload PDF documents, process them into searchable chunks, and ask questions about the content using AI - **completely free** with Google Gemini!

## Features

- **Document Upload & Processing**: Accept PDF uploads, extract text, and split into semantic chunks
- **RAG Pipeline**: Generate embeddings with Google Gemini, store vectors in Pinecone, and perform semantic search
- **Chat API**: Answer questions using retrieved context and Google Gemini AI
- **Document Management**: List, view, and delete documents with metadata
- **Health Checks**: Comprehensive health endpoints for monitoring
- **Free AI**: Uses Google Gemini API which offers generous free quotas

## Tech Stack

- **Go 1.21+** with Gin web framework
- **PostgreSQL** for document metadata and conversation history
- **Pinecone** for vector storage and similarity search
- **Google Gemini** for embeddings (text-embedding-004) and chat completions (gemini-1.5-flash)
- **UniPDF** for PDF text extraction
- **Docker** for containerization

## Quick Start

### Prerequisites

1. Go 1.21+ installed
2. Supabase account (PostgreSQL database - free tier available!)
3. Google Gemini API key (free!)
4. Pinecone account and API key

### Environment Setup

1. Copy environment template:
```bash
cp .env.example .env
```

2. Update `.env` with your configuration:
```env
PORT=8080
DATABASE_URL=postgresql://postgres:[YOUR-PASSWORD]@db.[YOUR-PROJECT-REF].supabase.co:5432/postgres
GEMINI_API_KEY=your-gemini-api-key
PINECONE_API_KEY=your-pinecone-api-key
PINECONE_ENVIRONMENT=us-east-1-aws
PINECONE_INDEX_NAME=document-intelligence
MAX_FILE_SIZE_MB=10
CHUNK_SIZE=1000
CHUNK_OVERLAP=200
```

### Running Locally

**Option 1: Using Makefile (Recommended)**
```bash
# Install dependencies
make deps

# Run the application
make run

# Or run in development mode with hot reload (requires air)
make dev

# Build the application
make build
```

**Option 2: Using Go directly**
```bash
# Install dependencies
go mod download

# Run the application
go run main.go
```

The server will start on `http://localhost:8080`

### Makefile Commands

The project includes a comprehensive Makefile with many useful commands:

```bash
make help          # Show all available commands
make deps          # Install dependencies
make run           # Run the application
make build         # Build binary
make test          # Run tests
make clean         # Clean build artifacts
make db-url        # Show how to get Supabase database URL
make db-status     # Check database connection
make docker-build  # Build Docker image
make up            # Start services with Docker Compose
make down          # Stop services
```

See `make help` for the complete list of available commands.

### Using Docker Compose

1. Set required environment variables:
```bash
export GEMINI_API_KEY=your-key-here
export PINECONE_API_KEY=your-key-here
```

2. Start services:
```bash
docker-compose up -d
```

## API Endpoints

### Health Checks
- `GET /health` - Comprehensive health check
- `GET /health/readiness` - Readiness probe
- `GET /health/liveness` - Liveness probe

### Document Upload
- `POST /api/upload` - Upload PDF document
- `GET /api/upload/:id/status` - Check processing status

### Document Management
- `GET /api/documents` - List documents (with pagination)
- `GET /api/documents/:id` - Get document details
- `DELETE /api/documents/:id` - Delete document and vectors
- `GET /api/documents/:id/summary` - Get document summary

### Chat/Q&A
- `POST /api/chat` - Ask questions about document
- `GET /api/conversations/:docId` - Get conversation history

## API Usage Examples

### Upload Document
```bash
curl -X POST http://localhost:8080/api/upload \
  -F "file=@document.pdf"
```

### Ask Question
```bash
curl -X POST http://localhost:8080/api/chat \
  -H "Content-Type: application/json" \
  -d '{
    "document_id": "document-uuid-here",
    "question": "What are the main conclusions?"
  }'
```

### List Documents
```bash
curl http://localhost:8080/api/documents?page=1&limit=10
```

## Configuration

### Environment Variables

| Variable               | Description                    | Default                 |
| ---------------------- | ------------------------------ | ----------------------- |
| `PORT`                 | Server port                    | `8080`                  |
| `DATABASE_URL`         | PostgreSQL connection string   | Required                |
| `GEMINI_API_KEY`       | Google Gemini API key          | Required                |
| `PINECONE_API_KEY`     | Pinecone API key               | Required                |
| `PINECONE_ENVIRONMENT` | Pinecone environment           | `us-east-1-aws`         |
| `PINECONE_INDEX_NAME`  | Pinecone index name            | `document-intelligence` |
| `MAX_FILE_SIZE_MB`     | Maximum upload size in MB      | `10`                    |
| `CHUNK_SIZE`           | Text chunk size for processing | `1000`                  |
| `CHUNK_OVERLAP`        | Overlap between chunks         | `200`                   |

### Database Setup (Supabase)

The application uses Supabase PostgreSQL and automatically runs migrations on startup.

#### Setting up Supabase:

1. **Create Supabase Account**
   - Go to [supabase.com](https://supabase.com)
   - Sign up for a free account

2. **Create a New Project**
   - Click "New Project"
   - Choose your organization
   - Enter project name: `document-intelligence`
   - Enter a secure database password
   - Select a region close to you
   - Click "Create new project"

3. **Get Database Connection String**
   - Go to Settings → Database
   - Find the "Connection String" section
   - Copy the URI format connection string
   - It will look like: `postgresql://postgres:[YOUR-PASSWORD]@db.[YOUR-PROJECT-REF].supabase.co:5432/postgres`
   - Replace `[YOUR-PASSWORD]` with your actual database password

4. **Configure Environment**
   ```bash
   # Get your Supabase connection details
   make db-url
   
   # Update your .env file with the Supabase DATABASE_URL
   ```

5. **Test Connection**
   ```bash
   # Check if your database connection works
   make db-status
   ```

The application will automatically create all necessary tables and indexes when you start it for the first time.

### Pinecone Setup

1. Create a new index in Pinecone with:
   - **Dimensions**: 768 (for Google Gemini text-embedding-004)
   - **Metric**: Cosine similarity
   - **Pod Type**: Starter (or higher based on needs)

## Development

### Project Structure
```
├── config/          # Configuration management
├── models/          # Data models and types
├── handlers/        # HTTP request handlers
├── services/        # Business logic services
├── database/        # Database connection and migrations
├── utils/           # Utility functions
├── main.go          # Application entry point
├── Dockerfile       # Container configuration
└── docker-compose.yml  # Local development setup
```

### Key Services

- **PDFProcessor**: Extracts text from PDFs and creates chunks
- **EmbeddingService**: Generates Google Gemini embeddings with retry logic
- **VectorStoreService**: Manages Pinecone vector operations
- **LLMService**: Handles Google Gemini chat completions for Q&A

### Adding Features

1. Create models in `models/`
2. Implement business logic in `services/`
3. Add HTTP handlers in `handlers/`
4. Register routes in `main.go`

## Deployment

### Railway Deployment

1. Connect your GitHub repository to Railway
2. Set environment variables in Railway dashboard
3. Deploy automatically on push

### Docker Deployment

1. Build image:
```bash
docker build -t document-intelligence-backend .
```

2. Run container:
```bash
docker run -p 8080:8080 \
  -e DATABASE_URL=your-db-url \
  -e GEMINI_API_KEY=your-key \
  -e PINECONE_API_KEY=your-key \
  document-intelligence-backend
```

## Monitoring

### Health Checks

- `/health` - Overall system health with service status
- `/health/readiness` - Database connectivity check  
- `/health/liveness` - Basic service availability

### Logging

The application uses structured logging with:
- Request/response logging via Gin middleware
- Service-level logging for debugging
- Error logging with context

## Security Considerations

- File type validation (PDF only)
- File size limits
- Input sanitization
- CORS configuration
- Request ID tracking
- Graceful error handling

## Performance

- Connection pooling for PostgreSQL
- Batch processing for embeddings
- Async document processing
- Efficient text chunking
- Vector search optimization

## Troubleshooting

### Common Issues

1. **PDF Processing Fails**
   - Check if PDF is encrypted
   - Verify file size limits
   - Ensure PDF is not corrupted

2. **Embedding Generation Errors**
   - Verify Gemini API key
   - Check rate limits
   - Monitor quota usage

3. **Vector Search Issues**
   - Confirm Pinecone configuration
   - Check index dimensions
   - Verify API connectivity

### Logs

Check application logs for detailed error information:
```bash
docker-compose logs app
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make changes with tests
4. Submit a pull request

## License

This project is licensed under the MIT License.
