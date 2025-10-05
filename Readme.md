# Distributed In-Memory Counter in Go


A fault-tolerant, eventually consistent, distributed in-memory counter written in Go.  
Each node communicates with its peers, propagates increments, and discovers new nodes dynamically — all without centralized coordination.

## Features

- **Service Discovery** via `/join` and heartbeats
- **Counter Replication** using eventual consistency
- **Fast Propagation** of increments
- **Failure Handling** via retries and backoff
- 90%+ **Unit Test Coverage**
- Integration tests simulating multi-node clusters

## Design Overview

### Service Discovery

   - Each node has a unique ID: `host:port`
   - Nodes are started with optional `--peers=host1:port1,...` flag
   - When a node joins another:
   - It sends a `/join` request
   - The peer responds with its full known peer list
   - The new node updates its peer map
   - Known peers are actively notified about the new node (`BroadcastJoin`)
   - Heartbeats (`/heartbeat`) run periodically to prune dead nodes

### Eventual Consistency in Counter

    - Each increment has a **UUID** (`id`) to prevent duplication
    - When `/increment` is called:
    - Local counter is incremented
    - The update is propagated to all peers via `/propagate`
    - Peers apply increments **only if unseen** (using a `seen` map)
    - Retries use exponential backoff for reliability

## Getting Started

###  Prerequisites

- Go 1.20+
- Ports `8081`, `8082`, `8083` free (or adjust)

## How to Run

### Start Node 1

```bash
go run cmd/main.go --port=8081
```

## Start Node 2

```bash
go run cmd/main.go --port=8082 --peers=localhost:8081
```

## Start Node 3

```bash
go run cmd/main.go --port=8083 --peers=localhost:8081
```

### Increment counter

curl -X POST localhost:8081/increment

# Check counts (on any node)

curl http://localhost:8081/count
curl http://localhost:8082/count
curl http://localhost:8083/count

# View known peers

curl http://localhost:8081/peers

### Running Tests

## Unit Tests + Coverage

go test ./internal/... -cover

## Integration Tests

go test ./test/integration -v


### Design Q&A

## How does your system handle network partitions?

- Each node works independently

- When partitions occur:

    - Increments are local

    - Updates fail to propagate but are retried with exponential backoff

- Once connectivity is restored:

    - Increments are retried and synchronized

- The system achieves eventual consistency, not strong consistency

## What are the limitations?

- No persistent storage: all data is in-memory

- No CRDT or vector clock — merges are based on deduplication only

- No quorum/consensus — propagation is best-effort

- Not suitable for strong consistency use cases (e.g., banking)