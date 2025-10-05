package discovery

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestAddAndGetPeers(t *testing.T) {
	ds := NewDiscoveryService("node1", "localhost:8080")
	peer := Peer{ID: "node2", Addr: "localhost:8081"}
	ds.AddPeer(peer)

	peers := ds.GetPeers()
	assert.Len(t, peers, 1)
	assert.Equal(t, "node2", peers[0].ID)
}

func TestAddPeerIgnoresSelf(t *testing.T) {
	ds := NewDiscoveryService("node1", "localhost:8080")
	peer := Peer{ID: "node1", Addr: "localhost:8080"}
	ds.AddPeer(peer)

	peers := ds.GetPeers()
	assert.Len(t, peers, 0)
}

func TestRemovePeer(t *testing.T) {
	ds := NewDiscoveryService("node1", "localhost:8080")
	ds.AddPeer(Peer{ID: "node2", Addr: "localhost:8081"})
	ds.RemovePeer("node2")

	peers := ds.GetPeers()
	assert.Len(t, peers, 0)
}

func TestJoinPeersSuccessful(t *testing.T) {
	// Mock peer server to return peer list
	mockPeer := NewDiscoveryService("mockPeer", "localhost:9090")
	mockPeer.AddPeer(Peer{ID: "nodeX", Addr: "localhost:9091"})

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var p Peer
		json.Unmarshal(body, &p)
		assert.Equal(t, "node1", p.ID) // ensure the joining node's ID is passed

		json.NewEncoder(w).Encode(mockPeer.GetPeers())
	}))
	defer ts.Close()

	ds := NewDiscoveryService("node1", "localhost:8080")
	ds.JoinPeers([]string{ts.Listener.Addr().String()})

	time.Sleep(500 * time.Millisecond) // allow goroutine to finish

	peers := ds.GetPeers()
	assert.Len(t, peers, 1)
	assert.Equal(t, "nodeX", peers[0].ID)
}

func TestStartHeartbeats_RemovesUnresponsivePeer(t *testing.T) {
	ds := NewDiscoveryService("node1", "localhost:8080")

	// Add an unresponsive peer (port closed)
	ds.AddPeer(Peer{ID: "badPeer", Addr: "127.0.0.1:65535"})

	// Start heartbeats (in background)
	go ds.StartHeartbeats()

	time.Sleep(6 * time.Second) // wait for 1 heartbeat cycle

	peers := ds.GetPeers()
	assert.Len(t, peers, 0) // peer should be removed
}

func TestStartHeartbeats_KeepsResponsivePeer(t *testing.T) {
	// Mock a working peer
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/heartbeat" {
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer ts.Close()

	ds := NewDiscoveryService("node1", "localhost:8080")
	ds.AddPeer(Peer{ID: "peer1", Addr: ts.Listener.Addr().String()})

	go ds.StartHeartbeats()
	time.Sleep(6 * time.Second)

	peers := ds.GetPeers()
	assert.Len(t, peers, 1)
	assert.Equal(t, "peer1", peers[0].ID)
}

func TestClusterRebalancingOnJoin(t *testing.T) {
	// Node B and C already connected
	nodeB := NewDiscoveryService("nodeB", "localhost:8081")
	nodeC := NewDiscoveryService("nodeC", "localhost:8082")

	nodeB.AddPeer(Peer{ID: "nodeC", Addr: "localhost:8082"})
	nodeC.AddPeer(Peer{ID: "nodeB", Addr: "localhost:8081"})

	// Setup mock B to return its known peers when A joins
	mockServerB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/join":
			var p Peer
			_ = json.NewDecoder(r.Body).Decode(&p)
			// B adds A to its list
			nodeB.AddPeer(p)
			// Return B's known peers (including C)
			json.NewEncoder(w).Encode(nodeB.GetPeers())
		}
	}))
	defer mockServerB.Close()

	// Node A wants to join B
	nodeA := NewDiscoveryService("nodeA", "localhost:8080")
	nodeA.JoinPeers([]string{mockServerB.Listener.Addr().String()})

	time.Sleep(500 * time.Millisecond)

	// A should now know both B and C (rebalance)
	peers := nodeA.GetPeers()
	var ids []string
	for _, p := range peers {
		ids = append(ids, p.ID)
	}

	assert.Contains(t, ids, "nodeB")
	assert.Contains(t, ids, "nodeC")
	assert.Len(t, ids, 2)
}
