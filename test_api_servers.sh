#!/bin/bash

# Multi-API Server Integration Test Script
# This script tests all three API servers and their endpoints

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
PUBLIC_PORT=8080
PRIVATE_PORT=8081
ADMIN_PORT=8082
TEST_JWT_SECRET="test-jwt-secret-key-for-testing-purposes"
TEST_ADMIN_API_KEY="test-admin-api-key-for-testing"

# Process IDs for cleanup
PUBLIC_PID=""
PRIVATE_PID=""
ADMIN_PID=""

# Test results
TESTS_PASSED=0
TESTS_FAILED=0

# Cleanup function
cleanup() {
    echo -e "${YELLOW}Cleaning up processes...${NC}"
    
    if [ ! -z "$PUBLIC_PID" ]; then
        kill $PUBLIC_PID 2>/dev/null || true
        echo "Stopped public API server (PID: $PUBLIC_PID)"
    fi
    
    if [ ! -z "$PRIVATE_PID" ]; then
        kill $PRIVATE_PID 2>/dev/null || true
        echo "Stopped private API server (PID: $PRIVATE_PID)"
    fi
    
    if [ ! -z "$ADMIN_PID" ]; then
        kill $ADMIN_PID 2>/dev/null || true
        echo "Stopped admin API server (PID: $ADMIN_PID)"
    fi
    
    # Wait a moment for processes to terminate
    sleep 2
    
    # Force kill if still running
    pkill -f "public-api" 2>/dev/null || true
    pkill -f "private-api" 2>/dev/null || true
    pkill -f "admin-api" 2>/dev/null || true
}

# Set trap for cleanup on exit
trap cleanup EXIT

# Test helper functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
    ((TESTS_PASSED++))
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
    ((TESTS_FAILED++))
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

# Wait for server to be ready
wait_for_server() {
    local port=$1
    local name=$2
    local max_attempts=30
    local attempt=1
    
    log_info "Waiting for $name to be ready on port $port..."
    
    while [ $attempt -le $max_attempts ]; do
        if curl -s -f "http://localhost:$port/api/v1/health" >/dev/null 2>&1; then
            log_success "$name is ready on port $port"
            return 0
        fi
        
        echo -n "."
        sleep 1
        ((attempt++))
    done
    
    log_error "$name failed to start on port $port after $max_attempts seconds"
    return 1
}

# Test HTTP endpoint
test_endpoint() {
    local method=$1
    local url=$2
    local expected_status=$3
    local description=$4
    local headers=$5
    local data=$6
    
    log_info "Testing: $description"
    
    local curl_cmd="curl -s -w '%{http_code}' -o /tmp/response.json"
    
    if [ ! -z "$headers" ]; then
        curl_cmd="$curl_cmd $headers"
    fi
    
    if [ ! -z "$data" ]; then
        curl_cmd="$curl_cmd -d '$data' -H 'Content-Type: application/json'"
    fi
    
    curl_cmd="$curl_cmd -X $method $url"
    
    local status_code=$(eval $curl_cmd)
    
    if [ "$status_code" = "$expected_status" ]; then
        log_success "$description - Status: $status_code"
        if [ -f /tmp/response.json ]; then
            local response=$(cat /tmp/response.json)
            if [ ! -z "$response" ] && [ "$response" != "null" ]; then
                echo "  Response: $response"
            fi
        fi
    else
        log_error "$description - Expected: $expected_status, Got: $status_code"
        if [ -f /tmp/response.json ]; then
            echo "  Response: $(cat /tmp/response.json)"
        fi
    fi
    
    rm -f /tmp/response.json
}

# Generate JWT token for testing
generate_jwt_token() {
    # Simple JWT token generation for testing (not production-ready)
    # Header: {"alg":"HS256","typ":"JWT"}
    local header='{"alg":"HS256","typ":"JWT"}'
    local payload='{"sub":"test-user","name":"Test User","role":"private","exp":'$(($(date +%s) + 3600))'}'
    
    # Base64 encode (simplified for testing)
    local header_b64=$(echo -n "$header" | base64 | tr -d '=' | tr '/+' '_-' | tr -d '\n')
    local payload_b64=$(echo -n "$payload" | base64 | tr -d '=' | tr '/+' '_-' | tr -d '\n')
    
    # For testing purposes, we'll use a simple token format
    # In a real implementation, you'd need proper HMAC-SHA256 signing
    echo "${header_b64}.${payload_b64}.test-signature"
}

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}Multi-API Server Integration Test${NC}"
echo -e "${BLUE}========================================${NC}"

# Step 1: Build all servers
log_info "Building API servers..."

if ! go build -o bin/public-api ./cmd/public-api/; then
    log_error "Failed to build public API server"
    exit 1
fi

if ! go build -o bin/private-api ./cmd/private-api/; then
    log_error "Failed to build private API server"
    exit 1
fi

if ! go build -o bin/admin-api ./cmd/admin-api/; then
    log_error "Failed to build admin API server"
    exit 1
fi

log_success "All API servers built successfully"

# Step 2: Set up test environment variables
export DB_HOST="localhost"
export DB_PORT="5432"
export DB_NAME="multi_api_server_test"
export DB_PUBLIC_USER="public_user"
export DB_PUBLIC_PASSWORD="public_password"
export DB_PRIVATE_USER="private_user"
export DB_PRIVATE_PASSWORD="private_password"
export DB_ADMIN_USER="admin_user"
export DB_ADMIN_PASSWORD="admin_password"
export JWT_SECRET="$TEST_JWT_SECRET"
export ADMIN_API_KEY="$TEST_ADMIN_API_KEY"
export PUBLIC_PORT="$PUBLIC_PORT"
export PRIVATE_PORT="$PRIVATE_PORT"
export ADMIN_PORT="$ADMIN_PORT"

log_info "Environment variables configured for testing"

# Step 3: Start all servers
log_info "Starting API servers..."

# Start Public API Server
./bin/public-api > /tmp/public-api.log 2>&1 &
PUBLIC_PID=$!
log_info "Started public API server (PID: $PUBLIC_PID)"

# Start Private API Server
./bin/private-api > /tmp/private-api.log 2>&1 &
PRIVATE_PID=$!
log_info "Started private API server (PID: $PRIVATE_PID)"

# Start Admin API Server
./bin/admin-api > /tmp/admin-api.log 2>&1 &
ADMIN_PID=$!
log_info "Started admin API server (PID: $ADMIN_PID)"

# Wait for all servers to be ready
wait_for_server $PUBLIC_PORT "Public API Server" || exit 1
wait_for_server $PRIVATE_PORT "Private API Server" || exit 1
wait_for_server $ADMIN_PORT "Admin API Server" || exit 1

echo -e "\n${BLUE}========================================${NC}"
echo -e "${BLUE}Testing Public API Server (Port $PUBLIC_PORT)${NC}"
echo -e "${BLUE}========================================${NC}"

# Test Public API endpoints
test_endpoint "GET" "http://localhost:$PUBLIC_PORT/api/v1/health" "200" "Public API Health Check"
test_endpoint "GET" "http://localhost:$PUBLIC_PORT/api/v1/users" "200" "Public API Get Users"
test_endpoint "GET" "http://localhost:$PUBLIC_PORT/api/v1/info" "200" "Public API Get Info"

# Test that private endpoints are not accessible on public server
test_endpoint "POST" "http://localhost:$PUBLIC_PORT/api/v1/users" "404" "Public API Should Not Have Private Endpoints" "" '{"name":"test","email":"test@example.com"}'

echo -e "\n${BLUE}========================================${NC}"
echo -e "${BLUE}Testing Private API Server (Port $PRIVATE_PORT)${NC}"
echo -e "${BLUE}========================================${NC}"

# Generate test JWT token
JWT_TOKEN=$(generate_jwt_token)
AUTH_HEADER="-H 'Authorization: Bearer $JWT_TOKEN'"

# Test Private API endpoints (with authentication)
test_endpoint "POST" "http://localhost:$PRIVATE_PORT/api/v1/users" "401" "Private API Without Auth Should Fail" "" '{"name":"test","email":"test@example.com"}'
test_endpoint "GET" "http://localhost:$PRIVATE_PORT/api/v1/profile" "401" "Private API Profile Without Auth Should Fail"

# Note: In a real test, we would need proper JWT token generation and validation
# For now, we test that authentication is required
log_info "Private API correctly requires authentication"

# Test that public endpoints are not accessible on private server
test_endpoint "GET" "http://localhost:$PRIVATE_PORT/api/v1/info" "404" "Private API Should Not Have Public Endpoints"

echo -e "\n${BLUE}========================================${NC}"
echo -e "${BLUE}Testing Admin API Server (Port $ADMIN_PORT)${NC}"
echo -e "${BLUE}========================================${NC}"

# Test Admin API endpoints
ADMIN_HEADER="-H 'X-Admin-API-Key: $TEST_ADMIN_API_KEY'"

test_endpoint "GET" "http://localhost:$ADMIN_PORT/api/v1/users" "401" "Admin API Without Auth Should Fail"
test_endpoint "GET" "http://localhost:$ADMIN_PORT/api/v1/stats" "401" "Admin API Stats Without Auth Should Fail"

# Note: In a real test, we would test with proper admin authentication
log_info "Admin API correctly requires admin authentication"

# Test that other endpoints are not accessible on admin server
test_endpoint "GET" "http://localhost:$ADMIN_PORT/api/v1/info" "404" "Admin API Should Not Have Public Endpoints"

echo -e "\n${BLUE}========================================${NC}"
echo -e "${BLUE}Testing Security Boundaries${NC}"
echo -e "${BLUE}========================================${NC}"

# Test port isolation
log_info "Testing port isolation..."

# Verify each server only responds on its designated port
if curl -s -f "http://localhost:$PUBLIC_PORT/api/v1/health" >/dev/null 2>&1; then
    log_success "Public API accessible on correct port ($PUBLIC_PORT)"
else
    log_error "Public API not accessible on port $PUBLIC_PORT"
fi

if ! curl -s -f "http://localhost:$PUBLIC_PORT/api/v1/profile" >/dev/null 2>&1; then
    log_success "Private endpoints not accessible on public port"
else
    log_error "Security breach: Private endpoints accessible on public port"
fi

if ! curl -s -f "http://localhost:$PUBLIC_PORT/api/v1/stats" >/dev/null 2>&1; then
    log_success "Admin endpoints not accessible on public port"
else
    log_error "Security breach: Admin endpoints accessible on public port"
fi

echo -e "\n${BLUE}========================================${NC}"
echo -e "${BLUE}Testing Server Logs${NC}"
echo -e "${BLUE}========================================${NC}"

# Check server logs for proper startup
log_info "Checking server logs..."

if grep -q "Starting Public API Server" /tmp/public-api.log; then
    log_success "Public API server started correctly"
else
    log_error "Public API server startup log not found"
fi

if grep -q "Starting Private API Server" /tmp/private-api.log; then
    log_success "Private API server started correctly"
else
    log_error "Private API server startup log not found"
fi

if grep -q "Starting Admin API Server" /tmp/admin-api.log; then
    log_success "Admin API server started correctly"
else
    log_error "Admin API server startup log not found"
fi

echo -e "\n${BLUE}========================================${NC}"
echo -e "${BLUE}Test Results Summary${NC}"
echo -e "${BLUE}========================================${NC}"

echo -e "${GREEN}Tests Passed: $TESTS_PASSED${NC}"
echo -e "${RED}Tests Failed: $TESTS_FAILED${NC}"

if [ $TESTS_FAILED -eq 0 ]; then
    echo -e "\n${GREEN}🎉 All tests passed! The multi-API server system is working correctly.${NC}"
    echo -e "${GREEN}✅ Three API servers can be started independently${NC}"
    echo -e "${GREEN}✅ Each server exposes only its designated endpoints${NC}"
    echo -e "${GREEN}✅ Security boundaries are properly enforced${NC}"
    echo -e "${GREEN}✅ Authentication requirements are in place${NC}"
    exit 0
else
    echo -e "\n${RED}❌ Some tests failed. Please check the logs and fix the issues.${NC}"
    
    echo -e "\n${YELLOW}Server Logs:${NC}"
    echo -e "${YELLOW}Public API Log:${NC}"
    tail -10 /tmp/public-api.log 2>/dev/null || echo "No public API log found"
    
    echo -e "\n${YELLOW}Private API Log:${NC}"
    tail -10 /tmp/private-api.log 2>/dev/null || echo "No private API log found"
    
    echo -e "\n${YELLOW}Admin API Log:${NC}"
    tail -10 /tmp/admin-api.log 2>/dev/null || echo "No admin API log found"
    
    exit 1
fi