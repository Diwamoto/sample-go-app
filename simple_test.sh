#!/bin/bash

echo "Building servers..."

echo "Building public API..."
if go build -o bin/public-api ./cmd/public-api/; then
    echo "✅ Public API built"
else
    echo "❌ Public API failed"
    exit 1
fi

echo "Building private API..."
if go build -o bin/private-api ./cmd/private-api/; then
    echo "✅ Private API built"
else
    echo "❌ Private API failed"
    exit 1
fi

echo "Building admin API..."
if go build -o bin/admin-api ./cmd/admin-api/; then
    echo "✅ Admin API built"
else
    echo "❌ Admin API failed"
    exit 1
fi

echo "All servers built successfully!"

echo "Testing help commands..."
./bin/public-api -help | head -3
./bin/private-api -help | head -3  
./bin/admin-api -help | head -3

echo "Running unit tests..."
go test ./internal/domain/... -v
go test ./internal/usecase/... -v
go test ./pkg/server/... -v

echo "All tests completed!"