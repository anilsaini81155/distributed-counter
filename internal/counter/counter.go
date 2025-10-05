package counter

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/anilsaini81155/distibuted-counter/internal/discovery"
	"github.com/google/uuid"
)

type Increment struct {
	ID    string `json:"id"`
	Delta int    `json:"delta"`
}

type CounterService struct {
	mu        sync.Mutex
	counter   int
	seen      map[string]bool
	discovery *discovery.DiscoveryService
	client    *http.Client
}

func NewCounterService(discovery *discovery.DiscoveryService) *CounterService {
	return &CounterService{
		counter:   0,
		seen:      make(map[string]bool),
		discovery: discovery,
		client:    &http.Client{Timeout: 2 * time.Second},
	}
}

func (cs *CounterService) IncrementLocal() int {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	id := uuid.New().String()
	cs.counter++
	cs.seen[id] = true
	go cs.propagateIncrement(id, 1)

	return cs.counter
}

func (cs *CounterService) propagateIncrement(id string, delta int) {
	inc := Increment{ID: id, Delta: delta}
	data, _ := json.Marshal(inc)

	for _, peer := range cs.discovery.GetPeers() {
		go func(addr string) {
			retries := 0
			maxRetries := 5
			backoff := time.Second

			for retries < maxRetries {
				resp, err := cs.client.Post("http://"+addr+"/propagate", "application/json", bytes.NewReader(data))
				if err == nil && resp.StatusCode == http.StatusOK {
					return
				}
				log.Printf("Retry %d: failed to propagate to %s\n", retries+1, addr)
				time.Sleep(backoff)
				backoff *= 2
				retries++
			}
		}(peer.Addr)
	}
}

func (cs *CounterService) HandlePropagation(inc Increment) {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	if cs.seen[inc.ID] {
		return
	}
	cs.counter += inc.Delta
	cs.seen[inc.ID] = true
}

func (cs *CounterService) GetCount() int {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	return cs.counter
}
