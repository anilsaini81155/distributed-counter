package main

import (
	"flag"
	"strings"

	"github.com/anilsaini81155/distibuted-counter/internal/counter"
	"github.com/anilsaini81155/distibuted-counter/internal/discovery"
	server "github.com/anilsaini81155/distibuted-counter/internal/http"
)

func main() {
	port := flag.String("port", "8080", "port to run the node on")
	peerStr := flag.String("peers", "", "comma-separated list of peers (host:port)")
	flag.Parse()

	addr := "localhost:" + *port
	selfID := addr

	d := discovery.NewDiscoveryService(selfID, addr)
	c := counter.NewCounterService(d)

	// Join peers if provided
	var peerList []string
	if *peerStr != "" {
		peerList = append(peerList, splitAndTrim(*peerStr)...)
		d.JoinPeers(peerList)
	}

	d.StartHeartbeats()
	server.SetupRoutes(addr, selfID, peerList, d, c)

	select {} // block forever
}

func splitAndTrim(peers string) []string {
	var out []string
	for _, p := range strings.Split(peers, ",") {
		out = append(out, strings.TrimSpace(p))
	}
	return out
}
