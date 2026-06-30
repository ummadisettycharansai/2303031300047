#!/bin/bash

# Affordmed Backend API Testing Script
# This script tests all API endpoints

set -e

BASE_URL="http://localhost:8080"
TIMEOUT=10

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "=================================================="
echo "Affordmed Backend API - Integration Test Suite"
echo "=================================================="
echo ""

# Function to make API calls
call_api() {
    local method=$1
    local endpoint=$2
    local data=$3
    local expected_status=$4
    
    echo -e "${YELLOW}Testing: $method $endpoint${NC}"
    
    if [ -z "$data" ]; then
        response=$(curl -s -w "\n%{http_code}" -X "$method" "$BASE_URL$endpoint" \
            -H "Content-Type: application/json" \
            --connect-timeout $TIMEOUT)
    else
        response=$(curl -s -w "\n%{http_code}" -X "$method" "$BASE_URL$endpoint" \
            -H "Content-Type: application/json" \
            -d "$data" \
            --connect-timeout $TIMEOUT)
    fi
    
    body=$(echo "$response" | head -n -1)
    status=$(echo "$response" | tail -n 1)
    
    if [ "$status" = "$expected_status" ]; then
        echo -e "${GREEN}✓ Status: $status${NC}"
    else
        echo -e "${RED}✗ Expected: $expected_status, Got: $status${NC}"
        echo "Response: $body"
        return 1
    fi
    
    echo "Response: $body" | head -c 200
    echo ""
    echo ""
}

# Test 1: Health Check
echo "1. Testing Health Check..."
call_api "GET" "/health" "" "200"

# Test 2: Liveness Probe
echo "2. Testing Liveness Probe..."
call_api "GET" "/health/live" "" "200"

# Test 3: Readiness Probe
echo "3. Testing Readiness Probe..."
call_api "GET" "/health/ready" "" "200"

# Test 4: Get Version
echo "4. Testing Get Version..."
call_api "GET" "/api/info/version" "" "200"

# Test 5: Register Application
echo "5. Testing Registration..."
REG_RESPONSE=$(curl -s -X POST "$BASE_URL/api/v1/auth/register" \
    -H "Content-Type: application/json" \
    -d '{
        "email": "2303031300047@paruluniversity.ac.in",
        "name": "Ummadisetty Charan Sai",
        "roll_no": "2303031300047",
        "github": "ummadisettycharansai",
        "access_code": "cJqaEB"
    }' \
    --connect-timeout $TIMEOUT)

echo "Registration Response: $REG_RESPONSE"
echo ""

# Extract client_id and client_secret
CLIENT_ID=$(echo "$REG_RESPONSE" | grep -o '"client_id":"[^"]*' | cut -d'"' -f4)
CLIENT_SECRET=$(echo "$REG_RESPONSE" | grep -o '"client_secret":"[^"]*' | cut -d'"' -f4)

if [ -z "$CLIENT_ID" ] || [ -z "$CLIENT_SECRET" ]; then
    echo -e "${RED}✗ Failed to extract credentials from registration response${NC}"
    echo "CLIENT_ID: $CLIENT_ID"
    echo "CLIENT_SECRET: $CLIENT_SECRET"
else
    echo -e "${GREEN}✓ Registration successful${NC}"
    echo "CLIENT_ID: $CLIENT_ID"
    echo "CLIENT_SECRET: $CLIENT_SECRET"
    echo ""
    
    # Test 6: Authenticate
    echo "6. Testing Authentication..."
    AUTH_RESPONSE=$(curl -s -X POST "$BASE_URL/api/v1/auth/authenticate" \
        -H "Content-Type: application/json" \
        -d "{
            \"client_id\": \"$CLIENT_ID\",
            \"client_secret\": \"$CLIENT_SECRET\"
        }" \
        --connect-timeout $TIMEOUT)
    
    echo "Authentication Response: $AUTH_RESPONSE"
    echo ""
    
    # Extract access token
    ACCESS_TOKEN=$(echo "$AUTH_RESPONSE" | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)
    
    if [ -z "$ACCESS_TOKEN" ]; then
        echo -e "${RED}✗ Failed to extract access token from authentication response${NC}"
    else
        echo -e "${GREEN}✓ Authentication successful${NC}"
        echo "ACCESS_TOKEN: $ACCESS_TOKEN"
        echo ""
        
        # Test 7: Get Protected Profile
        echo "7. Testing Protected Endpoint (Get Profile)..."
        call_api "GET" "/api/v1/profile" "" "200" \
            -H "Authorization: Bearer $ACCESS_TOKEN"
        
        curl -s -X GET "$BASE_URL/api/v1/profile" \
            -H "Authorization: Bearer $ACCESS_TOKEN" \
            -H "Content-Type: application/json" | head -c 200
        echo ""
        echo ""
        
        # Test 8: Get Status
        echo "8. Testing Protected Endpoint (Get Status)..."
        curl -s -X GET "$BASE_URL/api/v1/status" \
            -H "Authorization: Bearer $ACCESS_TOKEN" \
            -H "Content-Type: application/json" | head -c 200
        echo ""
        echo ""
    fi
fi

# Test 9: Test without auth (should fail)
echo "9. Testing Protected Endpoint Without Auth (Should Fail)..."
call_api "GET" "/api/v1/profile" "" "401"

echo ""
echo "=================================================="
echo "Test Suite Complete"
echo "=================================================="
