# Pinecone Troubleshooting Guide

## Common Pinecone Issues and Solutions

### 1. **"name resolver error: produced zero addresses"**

**Error Message:**
```
rpc error: code = Unavailable desc = name resolver error: produced zero addresses
```

**Root Cause:** This usually happens when:
- The Pinecone index doesn't exist yet
- The API key is incorrect or expired
- The index name is invalid
- Network connectivity issues

**Solutions:**

#### Solution 1: Check Your API Key
```bash
# Verify your API key is set correctly
echo $PINECONE_API_KEY

# If empty, set it:
export PINECONE_API_KEY="your-actual-api-key-here"
```

#### Solution 2: Let the App Auto-Create the Index
The application will automatically create the index if it doesn't exist. Make sure:
- Your API key has permission to create indexes
- The index name follows Pinecone naming rules (lowercase, alphanumeric, hyphens only)

#### Solution 3: Manual Index Creation
If auto-creation fails, create the index manually:

1. Go to [Pinecone Console](https://app.pinecone.io/)
2. Click "Create Index"
3. Use these settings:
   - **Name**: `document-intelligence` (or your `PINECONE_INDEX_NAME`)
   - **Dimensions**: `768` (for Gemini embeddings)
   - **Metric**: `cosine`
   - **Cloud**: `AWS`
   - **Region**: `us-east-1`

### 2. **Index Dimension Mismatch**

**Error Message:**
```
dimension mismatch: expected 1536, got 768
```

**Root Cause:** You're using OpenAI dimensions (1536) but Gemini produces 768-dimensional embeddings.

**Solution:** Recreate the index with correct dimensions:
```bash
# Delete the existing index from Pinecone Console and let the app recreate it
# OR specify the correct dimensions when creating manually
```

### 3. **Authentication Errors**

**Error Message:**
```
failed to create Pinecone client: authentication failed
```

**Solutions:**

#### Check API Key Format
- Pinecone API keys typically look like: `pc-abcd1234-1234-1234-1234-123456789abc`
- Make sure there are no extra spaces or quotes

#### Get a New API Key
1. Go to [Pinecone Console](https://app.pinecone.io/)
2. Go to "API Keys" section
3. Create a new API key
4. Update your `.env` file

### 4. **Rate Limiting**

**Error Message:**
```
rate limit exceeded
```

**Solutions:**
- Wait a few minutes before retrying
- Reduce batch size for vector operations
- Use exponential backoff (already implemented in the app)

### 5. **Network/Firewall Issues**

**Symptoms:**
- Timeouts
- Connection refused errors

**Solutions:**
- Check if your firewall blocks outgoing HTTPS connections
- Verify your network allows connections to `*.pinecone.io`
- Try from a different network to isolate network issues

### 6. **Index Not Ready**

**Error Message:**
```
index not ready
```

**Root Cause:** Newly created indexes take 30-60 seconds to become ready.

**Solution:** Wait and retry. The app will automatically retry with exponential backoff.

## Verification Steps

### Step 1: Test API Key
```bash
curl -i -X GET "https://api.pinecone.io/indexes" \
  -H "Api-Key: $PINECONE_API_KEY" \
  -H "X-Pinecone-API-Version: 2024-07"
```

### Step 2: Check Environment Variables
```bash
make env-check
```

### Step 3: Test Health Endpoint
```bash
curl -X GET http://localhost:8080/health | jq
```

### Step 4: Monitor Application Logs
```bash
# If using Docker Compose
docker-compose logs -f app

# Or if running directly
./main
```

## Getting Help

If issues persist:

1. **Check Pinecone Status**: [status.pinecone.io](https://status.pinecone.io/)
2. **Review Logs**: Look for detailed error messages in application logs
3. **Contact Support**: [Pinecone Support](https://support.pinecone.io/)

## Pinecone Resources

- [Pinecone Documentation](https://docs.pinecone.io/)
- [Go SDK Documentation](https://docs.pinecone.io/guides/get-started/go-quickstart)
- [Troubleshooting Guide](https://docs.pinecone.io/troubleshooting/)
- [Available Regions](https://docs.pinecone.io/troubleshooting/available-cloud-regions)
