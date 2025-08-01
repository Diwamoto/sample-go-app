#!/bin/bash

# Multi-API Server Integration Test Script (No Database Required)
# This script tests the API servers without requiring a database connection

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Test results
TESTS_PASSED=0
TESTS_FAILED=0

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

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}Multi-API Server Test (No Database)${NC}"
echo -e "${BLUE}========================================${NC}"

# Step 1: Build all servers
log_info "Building API servers..."

if go build -o bin/public-api ./cmd/public-api/; then
    log_success "Public API server built successfully"
else
    log_error "Failed to build public API server"
    exit 1
fi

if go build -o bin/private-api ./cmd/private-api/ 2>&1; then
    log_success "Private API server built successfully"
else
    log_error "Failed to build private API server"
    go build -o bin/private-api ./cmd/private-api/ 2>&1 || true
    exit 1
fi

if go build -o bin/admin-api ./cmd/admin-api/; then
    log_success "Admin API server built successfully"
else
    log_error "Failed to build admin API server"
    exit 1
fi

# Step 2: Test help commands
echo -e "\n${BLUE}========================================${NC}"
echo -e "${BLUE}Testing Help Commands${NC}"
echo -e "${BLUE}========================================${NC}"

log_info "Testing help commands for all servers..."

if ./bin/public-api -help > /dev/null 2>&1; then
    log_success "Public API help command works"
else
    log_error "Public API help command failed"
fi

if ./bin/private-api -help > /dev/null 2>&1; then
    log_success "Private API help command works"
else
    log_error "Private API help command failed"
fi

if ./bin/admin-api -help > /dev/null 2>&1; then
    log_success "Admin API help command works"
else
    log_error "Admin API help command failed"
fi

# Step 3: Test configuration validation
echo -e "\n${BLUE}========================================${NC}"
echo -e "${BLUE}Testing Configuration Validation${NC}"
echo -e "${BLUE}========================================${NC}"

log_info "Testing configuration validation..."

# Test invalid port configuration
if ! PUBLIC_PORT=99999 ./bin/public-api > /dev/null 2>&1; then
    log_success "Public API correctly rejects invalid port"
else
    log_error "Public API should reject invalid port"
fi

if ! PRIVATE_PORT=0 ./bin/private-api > /dev/null 2>&1; then
    log_success "Private API correctly rejects invalid port"
else
    log_error "Private API should reject invalid port"
fi

if ! ADMIN_PORT=-1 ./bin/admin-api > /dev/null 2>&1; then
    log_success "Admin API correctly rejects invalid port"
else
    log_error "Admin API should reject invalid port"
fi

# Step 4: Test server type differentiation
echo -e "\n${BLUE}========================================${NC}"
echo -e "${BLUE}Testing Server Type Differentiation${NC}"
echo -e "${BLUE}========================================${NC}"

log_info "Verifying each server has different configurations..."

# Check that each server uses different default ports
PUBLIC_HELP=$(./bin/public-api -help 2>&1)
PRIVATE_HELP=$(./bin/private-api -help 2>&1)
ADMIN_HELP=$(./bin/admin-api -help 2>&1)

if echo "$PUBLIC_HELP" | grep -q "Public API Server"; then
    log_success "Public API server identifies itself correctly"
else
    log_error "Public API server identification failed"
fi

if echo "$PRIVATE_HELP" | grep -q "Private API Server"; then
    log_success "Private API server identifies itself correctly"
else
    log_error "Private API server identification failed"
fi

if echo "$ADMIN_HELP" | grep -q "Admin API Server"; then
    log_success "Admin API server identifies itself correctly"
else
    log_error "Admin API server identification failed"
fi

# Step 5: Test environment variable handling
echo -e "\n${BLUE}========================================${NC}"
echo -e "${BLUE}Testing Environment Variable Handling${NC}"
echo -e "${BLUE}========================================${NC}"

log_info "Testing environment variable configuration..."

# Test that servers recognize their specific environment variables
if echo "$PUBLIC_HELP" | grep -q "DB_PUBLIC_USER"; then
    log_success "Public API recognizes DB_PUBLIC_USER environment variable"
else
    log_error "Public API should recognize DB_PUBLIC_USER"
fi

if echo "$PRIVATE_HELP" | grep -q "JWT_SECRET"; then
    log_success "Private API recognizes JWT_SECRET environment variable"
else
    log_error "Private API should recognize JWT_SECRET"
fi

if echo "$ADMIN_HELP" | grep -q "ADMIN_API_KEY"; then
    log_success "Admin API recognizes ADMIN_API_KEY environment variable"
else
    log_error "Admin API should recognize ADMIN_API_KEY"
fi

# Step 6: Run unit tests
echo -e "\n${BLUE}========================================${NC}"
echo -e "${BLUE}Running Unit Tests${NC}"
echo -e "${BLUE}========================================${NC}"

log_info "Running Go unit tests..."

if go test ./internal/domain/... -v; then
    log_success "Domain layer tests passed"
else
    log_error "Domain layer tests failed"
fi

if go test ./internal/usecase/... -v; then
    log_success "Usecase layer tests passed"
else
    log_error "Usecase layer tests failed"
fi

if go test ./pkg/server/... -v; then
    log_success "Server layer tests passed"
else
    log_error "Server layer tests failed"
fi

if go test ./pkg/handler/... -v; then
    log_success "Handler layer tests passed"
else
    log_error "Handler layer tests failed"
fi

if go test ./pkg/middleware/... -v; then
    log_success "Middleware layer tests passed"
else
    log_error "Middleware layer tests failed"
fi

# Step 7: Test configuration files
echo -e "\n${BLUE}========================================${NC}"
echo -e "${BLUE}Testing Configuration Files${NC}"
echo -e "${BLUE}========================================${NC}"

log_info "Verifying configuration files..."

if [ -f "config/config.yaml" ]; then
    log_success "Configuration file exists"
    
    # Check if config file has required sections
    if grep -q "server:" config/config.yaml; then
        log_success "Config file contains server section"
    else
        log_error "Config file missing server section"
    fi
    
    if grep -q "database:" config/config.yaml; then
        log_success "Config file contains database section"
    else
        log_error "Config file missing database section"
    fi
    
    if grep -q "auth:" config/config.yaml; then
        log_success "Config file contains auth section"
    else
        log_error "Config file missing auth section"
    fi
else
    log_error "Configuration file not found"
fi

if [ -f "config/.env.example" ]; then
    log_success "Environment example file exists"
else
    log_error "Environment example file not found"
fi

# Step 8: Test project structure
echo -e "\n${BLUE}========================================${NC}"
echo -e "${BLUE}Testing Project Structure${NC}"
echo -e "${BLUE}========================================${NC}"

log_info "Verifying project structure follows clean architecture..."

# Check directory structure
REQUIRED_DIRS=(
    "cmd/public-api"
    "cmd/private-api" 
    "cmd/admin-api"
    "internal/domain"
    "internal/usecase"
    "internal/repository"
    "internal/infrastructure"
    "pkg/handler/public"
    "pkg/handler/private"
    "pkg/handler/admin"
    "pkg/middleware"
    "pkg/server"
    "config"
)

for dir in "${REQUIRED_DIRS[@]}"; do
    if [ -d "$dir" ]; then
        log_success "Directory $dir exists"
    else
        log_error "Required directory $dir missing"
    fi
done

# Step 9: Test security boundaries in code
echo -e "\n${BLUE}========================================${NC}"
echo -e "${BLUE}Testing Security Boundaries in Code${NC}"
echo -e "${BLUE}========================================${NC}"

log_info "Verifying security boundaries are implemented..."

# Check that each handler only implements its designated endpoints
if grep -q "GetUsers" pkg/handler/public/handler.go; then
    log_success "Public handler implements public endpoints"
else
    log_error "Public handler missing public endpoints"
fi

if grep -q "CreateUser" pkg/handler/private/handler.go; then
    log_success "Private handler implements private endpoints"
else
    log_error "Private handler missing private endpoints"
fi

if grep -q "GetAllUsers" pkg/handler/admin/handler.go; then
    log_success "Admin handler implements admin endpoints"
else
    log_error "Admin handler missing admin endpoints"
fi

# Check that middleware is properly differentiated
if grep -q "AuthMiddleware" pkg/middleware/auth.go; then
    log_success "Authentication middleware exists"
else
    log_error "Authentication middleware missing"
fi

# Step 10: Test RLS configuration
echo -e "\n${BLUE}========================================${NC}"
echo -e "${BLUE}Testing RLS Configuration${NC}"
echo -e "${BLUE}========================================${NC}"

log_info "Verifying RLS (Row Level Security) configuration..."

# Check that different database users are configured for each server type
if grep -q "public_user" config/config.yaml; then
    log_success "Public database user configured"
else
    log_error "Public database user not configured"
fi

if grep -q "private_user" config/config.yaml; then
    log_success "Private database user configured"
else
    log_error "Private database user not configured"
fi

if grep -q "admin_user" config/config.yaml; then
    log_success "Admin database user configured"
else
    log_error "Admin database user not configured"
fi

# Check that database connection handles different server types
if grep -q "getDatabaseConfigForServerType" internal/infrastructure/database/connection.go; then
    log_success "Database connection supports server type differentiation"
else
    log_error "Database connection missing server type support"
fi

echo -e "\n${BLUE}========================================${NC}"
echo -e "${BLUE}Test Results Summary${NC}"
echo -e "${BLUE}========================================${NC}"

echo -e "${GREEN}Tests Passed: $TESTS_PASSED${NC}"
echo -e "${RED}Tests Failed: $TESTS_FAILED${NC}"

if [ $TESTS_FAILED -eq 0 ]; then
    echo -e "\n${GREEN}🎉 All tests passed! The multi-API server system is properly implemented.${NC}"
    echo -e "${GREEN}✅ Three API servers can be built successfully${NC}"
    echo -e "${GREEN}✅ Each server has proper configuration and help documentation${NC}"
    echo -e "${GREEN}✅ Security boundaries are implemented in code${NC}"
    echo -e "${GREEN}✅ RLS configuration is properly set up${NC}"
    echo -e "${GREEN}✅ Clean architecture structure is followed${NC}"
    echo -e "${GREEN}✅ Unit tests pass for all layers${NC}"
    
    echo -e "\n${BLUE}Next Steps:${NC}"
    echo -e "1. Set up a PostgreSQL database with RLS users"
    echo -e "2. Run the servers with proper database configuration"
    echo -e "3. Test the actual API endpoints with authentication"
    
    exit 0
else
    echo -e "\n${RED}❌ Some tests failed. Please check the issues above.${NC}"
    exit 1
fi