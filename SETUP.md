# Document Intelligence Backend - Setup Guide

This guide will help you set up and configure the Document Intelligence Backend for production use.

## Prerequisites

1. **Go 1.21+** - Install from [golang.org](https://golang.org/doc/install)
2. **Supabase Account** - PostgreSQL database hosting (free tier available!)
3. **Google Gemini API Key** - For embeddings and chat completions (free!)
4. **Pinecone Account** - For vector storage and search

## Environment Configuration

### 1. Copy Environment Template
```bash
cp .env.example .env
```

### 2. Configure Supabase Database

#### Step 1: Create Supabase Project
1. Go to [supabase.com](https://supabase.com) and sign up
2. Click "New Project"
3. Enter project name: `document-intelligence`
4. Create a strong database password
5. Select your preferred region
6. Click "Create new project" (takes ~2 minutes)

#### Step 2: Get Connection String
1. Go to Settings → Database in your Supabase dashboard
2. Find "Connection String" section
3. Copy the "URI" format string
4. Replace `[YOUR-PASSWORD]` with your actual password

```env
DATABASE_URL=postgresql://postgres:[YOUR-PASSWORD]@db.[YOUR-PROJECT-REF].supabase.co:5432/postgres
```

Example:
```env
DATABASE_URL=postgresql://postgres:mySecurePassword123@db.abcdefghijklmnop.supabase.co:5432/postgres
```

### 3. Google Gemini Configuration
Get your free API key from [Google AI Studio](https://aistudio.google.com/app/apikey):
```env
GEMINI_API_KEY=your-gemini-api-key-here
```

### 4. Pinecone Setup

#### Step 1: Create Pinecone Account
1. Sign up at [pinecone.io](https://www.pinecone.io/)
2. Get your API key from the dashboard

#### Step 2: Create Index
1. Go to Pinecone console
2. Create a new index with these settings:
   - **Name**: `document-intelligence` (or your preferred name)
   - **Dimensions**: `768` (for Google Gemini text-embedding-004)
   - **Metric**: `cosine`
   - **Pod Type**: `starter` (free tier) or `p1.x1` (paid)
   - **Environment**: Choose your preferred region

#### Step 3: Get Index Host
After creating the index, get the host URL from the Pinecone dashboard. It will look like:
```
https://document-intelligence-abc123.svc.us-east-1-aws.pinecone.io
```

#### Step 4: Configure Environment
```env
GEMINI_API_KEY=your-gemini-api-key
PINECONE_API_KEY=your-pinecone-api-key
PINECONE_ENVIRONMENT=us-east-1-aws
PINECONE_INDEX_NAME=document-intelligence
```

### 5. Additional Configuration
```env
PORT=8080
MAX_FILE_SIZE_MB=10
CHUNK_SIZE=1000
CHUNK_OVERLAP=200
```

## Database Setup

### Supabase Database (Recommended)
The application is configured to work with Supabase PostgreSQL:

1. **Verify Connection**
   ```bash
   # Check your database URL format
   make db-url
   
   # Test the connection
   make db-status
   ```

2. **Manual Migration (if needed)**
   ```bash
   make db-migrate
   ```

3. **Supabase Dashboard**
   - View your tables in the Supabase dashboard
   - Go to Table Editor to see the created tables:
     - `documents` - Document metadata
     - `document_chunks` - Text chunks with embeddings
     - `conversations` - Chat history

### Database Tables Created Automatically
The application creates these tables on first run:
- **documents**: Stores PDF metadata and processing status
- **document_chunks**: Stores text chunks with vector IDs
- **conversations**: Stores chat history and Q&A pairs

## Running the Application

### Development Mode
```bash
# Install dependencies
go mod download

# Run the application
go run main.go
```

### Production Mode with Docker
```bash
# Build and run with Docker Compose
docker-compose up -d

# Or build and run manually
docker build -t document-intelligence-backend .
docker run -p 8080:8080 --env-file .env document-intelligence-backend
```

## Verification

### 1. Health Check
```bash
curl http://localhost:8080/health
```

Expected response:
```json
{
  "data": {
    "status": "healthy",
    "timestamp": "2024-01-20T10:30:00Z",
    "services": {
      "database": "healthy",
      "vector_store": "healthy"
    },
    "version": "1.0.0"
  },
  "message": "Health check completed"
}
```

### 2. Test Document Upload
```bash
curl -X POST http://localhost:8080/api/upload \
  -F "file=@sample.pdf"
```

### 3. Test Chat
```bash
curl -X POST http://localhost:8080/api/chat \
  -H "Content-Type: application/json" \
  -d '{
    "document_id": "your-document-id",
    "question": "What is this document about?"
  }'
```

## Troubleshooting

### Common Issues

1. **Database Connection Failed**
   - Check PostgreSQL is running
   - Verify DATABASE_URL format
   - Ensure database exists

2. **Gemini API Errors**
   - Verify API key is correct
   - Check Google AI Studio quotas
   - Monitor rate limits

3. **Pinecone Connection Issues**
   - Verify API key and index name
   - Check index dimensions (must be 768)
   - Ensure index is in "Ready" state

4. **PDF Processing Fails**
   - Check file size limits
   - Verify PDF is not corrupted or encrypted
   - Monitor application logs

### Log Monitoring
```bash
# Docker Compose
docker-compose logs -f app

# Direct run
# Logs will appear in console
```

## Production Deployment

### Railway Deployment
1. Connect GitHub repository to Railway
2. Set environment variables in Railway dashboard
3. Deploy automatically on push

### Environment Variables for Railway
```
PORT=8080
DATABASE_URL=postgresql://...  # From Railway PostgreSQL addon
GEMINI_API_KEY=...
PINECONE_API_KEY=...
PINECONE_ENVIRONMENT=us-east-1-aws
PINECONE_INDEX_NAME=document-intelligence
MAX_FILE_SIZE_MB=10
CHUNK_SIZE=1000
CHUNK_OVERLAP=200
```

### Performance Tuning
- Adjust `CHUNK_SIZE` based on your document types
- Increase `MAX_FILE_SIZE_MB` if needed
- Monitor Pinecone quota and upgrade plan as needed
- Consider connection pooling for high traffic

## Security Considerations

### Production Settings
1. Use strong database passwords
2. Restrict CORS origins in production
3. Implement authentication if needed
4. Use HTTPS in production
5. Monitor API usage and costs

### Environment Security
- Never commit `.env` files
- Use secret management in production
- Rotate API keys regularly
- Monitor access logs

## Support

For issues and questions:
1. Check the logs for error details
2. Verify all environment variables are set
3. Test individual components (database, Gemini, Pinecone)
4. Review the API documentation in README.md
