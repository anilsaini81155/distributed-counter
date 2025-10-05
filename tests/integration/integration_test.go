package integration

import (
	"encoding/json"
	"net/http"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func runNode(port string, peers []string) *exec.Cmd {
	args := []string{"run", "cmd/main.go", "--port=" + port}
	if len(peers) > 0 {
		args = append(args, "--peers="+peers[0])
	}
	cmd := exec.Command("go", args...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	_ = cmd.Start()
	time.Sleep(2 * time.Second)
	return cmd
}

func TestMultiNodeIncrement(t *testing.T) {
	node1 := runNode("8081", []string{})
	node2 := runNode("8082", []string{"localhost:8081"})

	defer node1.Process.Kill()
	defer node2.Process.Kill()

	// Increment on node1
	http.Post("http://localhost:8081/increment", "application/json", nil)

	time.Sleep(2 * time.Second) // wait for propagation

	resp, _ := http.Get("http://localhost:8082/count")
	defer resp.Body.Close()

	var data map[string]int
	json.NewDecoder(resp.Body).Decode(&data)
	assert.Equal(t, 1, data["count"])
}
