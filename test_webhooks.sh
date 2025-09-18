#!/bin/bash

# Test script for webhook service
# This script demonstrates the basic test scenario

echo "=== Webhook Service Test Script ==="
echo

# Base URL for the service
BASE_URL="http://localhost:8080"

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if service is running
echo "Checking service health..."
if ! curl -s "$BASE_URL/health" > /dev/null; then
    echo "❌ Service is not running. Please start it first with: go run main.go"
    exit 1
fi
echo -e "${GREEN}✓ Service is running${NC}"
echo

# Step 1: Register first webhook
echo "Step 1: Registering first webhook (httpbin.org)..."
WEBHOOK1_RESPONSE=$(curl -s -X POST "$BASE_URL/webhooks" \
  -H "Content-Type: application/json" \
  -d '{"url":"https://httpbin.org/post"}')
WEBHOOK1_ID=$(echo "$WEBHOOK1_RESPONSE" | grep -o '"id":"[^"]*' | cut -d'"' -f4)
echo -e "${GREEN}✓ Registered webhook 1: $WEBHOOK1_ID${NC}"
echo "Response: $WEBHOOK1_RESPONSE"
echo

# Step 2: Register second webhook
echo "Step 2: Registering second webhook (webhook.site)..."
echo -e "${YELLOW}Note: For webhook.site, visit https://webhook.site to get your unique URL${NC}"
echo "Using httpbin.org/anything as fallback..."
WEBHOOK2_RESPONSE=$(curl -s -X POST "$BASE_URL/webhooks" \
  -H "Content-Type: application/json" \
  -d '{"url":"https://httpbin.org/anything"}')
WEBHOOK2_ID=$(echo "$WEBHOOK2_RESPONSE" | grep -o '"id":"[^"]*' | cut -d'"' -f4)
echo -e "${GREEN}✓ Registered webhook 2: $WEBHOOK2_ID${NC}"
echo "Response: $WEBHOOK2_RESPONSE"
echo

# Step 3: List all webhooks
echo "Step 3: Listing all registered webhooks..."
curl -s "$BASE_URL/webhooks" | python3 -m json.tool 2>/dev/null || curl -s "$BASE_URL/webhooks"
echo
echo

# Step 4: Create an order
echo "Step 4: Creating an order..."
ORDER_RESPONSE=$(curl -s -X POST "$BASE_URL/orders" \
  -H "Content-Type: application/json" \
  -d '{
    "customer_name": "John Doe",
    "total_amount": 99.99
  }')
echo -e "${GREEN}✓ Order created${NC}"
echo "Response: $ORDER_RESPONSE"
echo

# Wait for webhooks to be delivered
echo "Waiting 3 seconds for webhooks to be delivered..."
sleep 3
echo

# Step 5: Test with multiple orders
echo "Step 5: Creating multiple orders to test concurrent webhook delivery..."
for i in {1..3}; do
    curl -s -X POST "$BASE_URL/orders" \
      -H "Content-Type: application/json" \
      -d "{
        \"customer_name\": \"Customer $i\",
        \"total_amount\": $((RANDOM % 500 + 50)).$((RANDOM % 99))
      }" > /dev/null
    echo -e "${GREEN}✓ Order $i created${NC}"
done
echo

# Step 6: Clean up - Delete webhooks
echo "Step 6: Cleaning up - Deleting webhooks..."
curl -s -X DELETE "$BASE_URL/webhooks/$WEBHOOK1_ID"
echo -e "${GREEN}✓ Deleted webhook 1${NC}"
curl -s -X DELETE "$BASE_URL/webhooks/$WEBHOOK2_ID"
echo -e "${GREEN}✓ Deleted webhook 2${NC}"
echo

# Final webhook list
echo "Final webhook list (should be empty):"
curl -s "$BASE_URL/webhooks" | python3 -m json.tool 2>/dev/null || curl -s "$BASE_URL/webhooks"
echo

echo -e "${GREEN}=== Test Complete ===${NC}"
echo "Check the service logs to see webhook delivery details!"
echo "For httpbin.org webhooks, you can check the responses in the service logs."
echo "For webhook.site, visit your unique URL to see the received webhooks."