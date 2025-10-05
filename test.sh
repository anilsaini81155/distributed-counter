#!/bin/bash

echo "Running Unit Tests..."
go test ./internal/... -coverprofile=coverage.out
go tool cover -func=coverage.out

echo "Running Integration Tests..."
go test ./test/integration -v
