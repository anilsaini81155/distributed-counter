package counter

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anilsaini81155/distibuted-counter/internal/discovery"
	"github.com/stretchr/testify/assert"
)

func TestIncrementLocal(t *testing.T) {
	ds := discovery.NewDiscoveryService("node1", "localhost:8080")
	cs := NewCounterService(ds)

	initial := cs.GetCount()
	cs.IncrementLocal()
	after := cs.GetCount()

	assert.Equal(t, initial+1, after)
}

func TestDeduplication(t *testing.T) {
	ds := discovery.NewDiscoveryService("node1", "localhost:8080")
	cs := NewCounterService(ds)

	inc := Increment{ID: "abc-123", Delta: 1}
	cs.HandlePropagation(inc)
	cs.HandlePropagation(inc) // second call should be ignored

	assert.Equal(t, 1, cs.GetCount())
}

func TestIncrementLocal_IncrementsAndPropagates(t *testing.T) {
	var called int32 = 0

	// Set up mock peer server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/propagate" {
			body, _ := io.ReadAll(r.Body)
			var inc Increment
			_ = json.Unmarshal(body, &inc)

			assert.NotEmpty(t, inc.ID)
			assert.Equal(t, 1, inc.Delta)
			atomic.AddInt32(&called, 1)
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer ts.Close()

	// Create a fake peer
	d := discovery.NewDiscoveryService("node1", "localhost:8080")
	d.AddPeer(discovery.Peer{ID: "peer1", Addr: ts.Listener.Addr().String()})

	c := NewCounterService(d)
	result := c.IncrementLocal()

	assert.Equal(t, 1, result)

	// Allow time for propagation to occur
	time.Sleep(200 * time.Millisecond)

	assert.Equal(t, int32(1), atomic.LoadInt32(&called))
}

func TestHandlePropagation_OnceOnly(t *testing.T) {
	d := discovery.NewDiscoveryService("node1", "localhost:8080")
	c := NewCounterService(d)

	id := "test-increment-id"
	c.HandlePropagation(Increment{ID: id, Delta: 1})
	c.HandlePropagation(Increment{ID: id, Delta: 1}) // Duplicate should be ignored

	assert.Equal(t, 1, c.GetCount())
}

func TestGetCount(t *testing.T) {
	d := discovery.NewDiscoveryService("node1", "localhost:8080")
	c := NewCounterService(d)

	assert.Equal(t, 0, c.GetCount())

	c.IncrementLocal()
	assert.Equal(t, 1, c.GetCount())
}

func TestPropagateIncrement_RetryOnFailure(t *testing.T) {
	retries := int32(0)

	// mock peer that always fails
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&retries, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	d := discovery.NewDiscoveryService("node1", "localhost:8080")
	d.AddPeer(discovery.Peer{ID: "peer1", Addr: ts.Listener.Addr().String()})

	c := NewCounterService(d)

	// force propagation manually
	c.propagateIncrement("fail-test", 1)

	time.Sleep(3 * time.Second) // allow retries

	// Should have retried multiple times
	assert.GreaterOrEqual(t, atomic.LoadInt32(&retries), int32(3))
}
