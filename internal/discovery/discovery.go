package discovery

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

type Peer struct {
	ID       string    `json:"id"`
	Addr     string    `json:"addr"`
	LastSeen time.Time `json:"-"`
}

type DiscoveryService struct {
	SelfID     string
	Addr       string
	peers      map[string]Peer
	mu         sync.RWMutex
	httpClient *http.Client
}

func NewDiscoveryService(selfID, addr string) *DiscoveryService {
	return &DiscoveryService{
		SelfID:     selfID,
		Addr:       addr,
		peers:      make(map[string]Peer),
		httpClient: &http.Client{Timeout: 2 * time.Second},
	}
}

func (ds *DiscoveryService) AddPeer(peer Peer) {
	if peer.ID == ds.SelfID {
		return
	}
	ds.mu.Lock()
	defer ds.mu.Unlock()
	peer.LastSeen = time.Now()
	ds.peers[peer.ID] = peer
}

func (ds *DiscoveryService) RemovePeer(id string) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	delete(ds.peers, id)
}

func (ds *DiscoveryService) GetPeers() []Peer {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	peers := make([]Peer, 0, len(ds.peers))
	for _, p := range ds.peers {
		peers = append(peers, p)
	}
	return peers
}

func (ds *DiscoveryService) JoinPeers(initialPeers []string) {
	for _, peerAddr := range initialPeers {
		go func(addr string) {
			joinReq := Peer{ID: ds.SelfID, Addr: ds.Addr}
			buf, _ := json.Marshal(joinReq)
			resp, err := ds.httpClient.Post("http://"+addr+"/join", "application/json", bytes.NewReader(buf))
			if err != nil {
				log.Println("Failed to join:", addr, err)
				return
			}
			defer resp.Body.Close()

			var peers []Peer
			if err := json.NewDecoder(resp.Body).Decode(&peers); err != nil {
				log.Println("Error decoding peer list:", err)
				return
			}

			for _, p := range peers {
				ds.AddPeer(p)
				if p.ID != ds.SelfID {
					go ds.sendJoinToPeer(p.Addr)
				}
			}
		}(peerAddr)
	}
}

func (ds *DiscoveryService) sendJoinToPeer(addr string) {
	joinReq := Peer{ID: ds.SelfID, Addr: ds.Addr}
	buf, _ := json.Marshal(joinReq)
	_, err := ds.httpClient.Post("http://"+addr+"/join", "application/json", bytes.NewReader(buf))
	if err != nil {
		log.Println("Failed to inform peer:", addr, err)
	}
}

func (ds *DiscoveryService) StartHeartbeats() {
	ticker := time.NewTicker(5 * time.Second)
	go func() {
		for range ticker.C {
			ds.checkHeartbeats()
		}
	}()
}

func (ds *DiscoveryService) checkHeartbeats() {
	ds.mu.RLock()
	peers := ds.GetPeers()
	ds.mu.RUnlock()

	for _, peer := range peers {
		go func(p Peer) {
			resp, err := ds.httpClient.Post("http://"+p.Addr+"/heartbeat", "application/json", nil)
			if err != nil || resp.StatusCode != http.StatusOK {
				log.Println("Peer down:", p.ID)
				ds.RemovePeer(p.ID)
			} else {
				ds.AddPeer(p) // update last seen
			}
		}(peer)
	}
}

func (ds *DiscoveryService) BroadcastJoin(peer Peer) {
	for _, p := range ds.GetPeers() {
		if p.ID == peer.ID || p.ID == ds.SelfID {
			continue
		}

		go func(target Peer) {
			buf, _ := json.Marshal(peer)
			_, err := ds.httpClient.Post("http://"+target.Addr+"/join", "application/json", bytes.NewReader(buf))
			if err != nil {
				// log for debugging
			}
		}(p)
	}
}
