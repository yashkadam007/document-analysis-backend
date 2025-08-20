#!/bin/bash

# Test script for Document Intelligence Backend API
# Run this after starting the server to verify all endpoints work

BASE_URL="http://localhost:8080"

echo "🚀 Testing Document Intelligence Backend API"
echo "============================================="

# Test 1: Health Check
echo "📋 1. Testing Health Check..."
response=$(curl -s -w "%{http_code}" -o /tmp/health_response.json "$BASE_URL/health")
http_code="${response: -3}"

if [ "$http_code" = "200" ]; then
    echo "✅ Health check passed"
    echo "   Response: $(cat /tmp/health_response.json | jq -r '.data.status // "unknown"')"
else
    echo "❌ Health check failed (HTTP $http_code)"
    cat /tmp/health_response.json
    exit 1
fi

# Test 2: Liveness Check
echo ""
echo "💓 2. Testing Liveness Check..."
response=$(curl -s -w "%{http_code}" -o /tmp/liveness_response.json "$BASE_URL/health/liveness")
http_code="${response: -3}"

if [ "$http_code" = "200" ]; then
    echo "✅ Liveness check passed"
else
    echo "❌ Liveness check failed (HTTP $http_code)"
    cat /tmp/liveness_response.json
fi

# Test 3: Readiness Check
echo ""
echo "🔧 3. Testing Readiness Check..."
response=$(curl -s -w "%{http_code}" -o /tmp/readiness_response.json "$BASE_URL/health/readiness")
http_code="${response: -3}"

if [ "$http_code" = "200" ]; then
    echo "✅ Readiness check passed"
else
    echo "❌ Readiness check failed (HTTP $http_code)"
    echo "   This usually means database connection issues"
    cat /tmp/readiness_response.json
fi

# Test 4: List Documents (should work even when empty)
echo ""
echo "📄 4. Testing List Documents..."
response=$(curl -s -w "%{http_code}" -o /tmp/docs_response.json "$BASE_URL/api/documents")
http_code="${response: -3}"

if [ "$http_code" = "200" ]; then
    echo "✅ List documents endpoint working"
    doc_count=$(cat /tmp/docs_response.json | jq -r '.data.total // 0')
    echo "   Found $doc_count documents"
else
    echo "❌ List documents failed (HTTP $http_code)"
    cat /tmp/docs_response.json
fi

# Test 5: Root Endpoint
echo ""
echo "🏠 5. Testing Root Endpoint..."
response=$(curl -s -w "%{http_code}" -o /tmp/root_response.json "$BASE_URL/")
http_code="${response: -3}"

if [ "$http_code" = "200" ]; then
    echo "✅ Root endpoint working"
    service_name=$(cat /tmp/root_response.json | jq -r '.service // "unknown"')
    echo "   Service: $service_name"
else
    echo "❌ Root endpoint failed (HTTP $http_code)"
    cat /tmp/root_response.json
fi

# Clean up temp files
rm -f /tmp/health_response.json /tmp/liveness_response.json /tmp/readiness_response.json /tmp/docs_response.json /tmp/root_response.json

echo ""
echo "🎉 API test completed!"
echo ""
echo "Next steps:"
echo "1. Test file upload: curl -X POST $BASE_URL/api/upload -F \"file=@sample.pdf\""
echo "2. Test chat: curl -X POST $BASE_URL/api/chat -H \"Content-Type: application/json\" -d '{\"document_id\":\"uuid\",\"question\":\"What is this about?\"}'"
echo ""
echo "📖 See SETUP.md for complete configuration guide"
