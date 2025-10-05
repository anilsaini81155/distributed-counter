test:
	go test ./internal/... -coverprofile=coverage.out
	go tool cover -func=coverage.out

integration:
	go test ./test/integration -v

run:
	go run cmd/main.go --port=8080
