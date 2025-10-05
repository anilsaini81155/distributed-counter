# Distributed In-Memory Counter in Go

## Overview

This system consists of multiple Go nodes that:
- Discover each other dynamically
- Maintain a distributed in-memory counter
- Propagate increments across the network
- Handle failures with retries and health checks

## Features

- [x] Dynamic peer discovery
- [x] Heartbeat-based health checks
- [x] Distributed counter with deduplication
- [x] Exponential backoff on propagation failure

## How to Run

### Start Node 1

```bash
go run cmd/main.go --port=8080
```

## Start Node 2

```bash
go run cmd/main.go --port=8081 --peers=localhost:8080
```

### Increment & View Count

curl -X POST localhost:8080/increment
curl localhost:8081/count

go test ./internal/discovery -v -cover

go test ./internal/counter -v -cover