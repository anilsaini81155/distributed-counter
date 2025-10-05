package http

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/anilsaini81155/distibuted-counter/internal/counter"
	"github.com/anilsaini81155/distibuted-counter/internal/discovery"
	"github.com/stretchr/testify/assert"
)

func TestIncrementAndCount(t *testing.T) {
	d := discovery.NewDiscoveryService("node1", "localhost:8080")
	c := counter.NewCounterService(d)

	// Setup routes
	SetupRoutes("localhost:8080", "node1", []string{}, d, c)

	// Test /increment
	req := httptest.NewRequest(http.MethodPost, "/increment", nil)
	w := httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Test /count
	req = httptest.NewRequest(http.MethodGet, "/count", nil)
	w = httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(w, req)

	var body map[string]int
	json.NewDecoder(w.Body).Decode(&body)
	assert.Equal(t, 1, body["count"])
}

func TestJoinEndpoint(t *testing.T) {
	d := discovery.NewDiscoveryService("node1", "localhost:8080")
	c := counter.NewCounterService(d)
	SetupRoutes("localhost:8080", "node1", []string{}, d, c)

	peer := discovery.Peer{ID: "node2", Addr: "localhost:8081"}
	b, _ := json.Marshal(peer)

	req := httptest.NewRequest(http.MethodPost, "/join", bytes.NewReader(b))
	w := httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "localhost:8081")
}
