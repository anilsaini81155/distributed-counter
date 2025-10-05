package integration

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func waitForPeer(node string, expectedID string, retries int) bool {
	for i := 0; i < retries; i++ {
		resp, err := http.Get("http://" + node + "/peers")
		if err != nil {
			time.Sleep(time.Second)
			continue
		}
		defer resp.Body.Close()

		var peers []map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&peers)

		for _, p := range peers {
			if p["id"] == expectedID {
				return true
			}
		}
		time.Sleep(1 * time.Second)
	}
	return false
}

func TestClusterRebalancing(t *testing.T) {
	node1 := runNode("8081", []string{})
	node2 := runNode("8082", []string{"localhost:8081"})
	node3 := runNode("8083", []string{"localhost:8081"})

	defer node1.Process.Kill()
	defer node2.Process.Kill()
	defer node3.Process.Kill()

	ok1 := waitForPeer("localhost:8082", "localhost:8083", 5)
	ok2 := waitForPeer("localhost:8083", "localhost:8082", 5)

	assert.True(t, ok1, "Node2 should know about Node3")
	assert.True(t, ok2, "Node3 should know about Node2")
}
