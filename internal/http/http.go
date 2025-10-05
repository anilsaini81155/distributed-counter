package http

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/anilsaini81155/distibuted-counter/internal/counter"
	"github.com/anilsaini81155/distibuted-counter/internal/discovery"
)

func SetupRoutes(addr, id string, peers []string, d *discovery.DiscoveryService, c *counter.CounterService) {
	http.HandleFunc("/join", func(w http.ResponseWriter, r *http.Request) {
		var p discovery.Peer
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		d.AddPeer(p)

		// Broadcast new peer to other known peers
		go d.BroadcastJoin(p)
		json.NewEncoder(w).Encode(d.GetPeers())
	})

	http.HandleFunc("/peers", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(d.GetPeers())
	})

	http.HandleFunc("/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	http.HandleFunc("/increment", func(w http.ResponseWriter, r *http.Request) {
		count := c.IncrementLocal()
		w.Write([]byte(`{"count":` + string(rune(count)) + `}`))
	})

	http.HandleFunc("/count", func(w http.ResponseWriter, r *http.Request) {
		count := c.GetCount()
		json.NewEncoder(w).Encode(map[string]int{"count": count})
	})

	http.HandleFunc("/propagate", func(w http.ResponseWriter, r *http.Request) {
		var inc counter.Increment
		if err := json.NewDecoder(r.Body).Decode(&inc); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		c.HandlePropagation(inc)
	})

	go func() {
		log.Println("Node started at", addr)
		log.Fatal(http.ListenAndServe(addr, nil))
	}()
}
