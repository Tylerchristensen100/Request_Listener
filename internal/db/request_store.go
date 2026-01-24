package db

import (
	"sync"
	"time"

	"github.com/tylerchristensen100/request_listener/internal/models"
)

type requestStore struct {
	mu       sync.RWMutex
	requests map[string][]models.Request
	ttl      time.Duration
}

func newRequestStore(ttl time.Duration) *requestStore {
	s := &requestStore{
		requests: make(map[string][]models.Request),
		ttl:      ttl,
	}
	go s.cleanupWorker()
	return s
}

func (s *requestStore) cleanupWorker() {
	ticker := time.NewTicker(1 * time.Minute)
	for range ticker.C {
		s.clean()
	}
}

func (s *requestStore) clean() {
	s.mu.Lock()
	defer s.mu.Unlock()

	expirationThreshold := time.Now().Add(-s.ttl)

	for origin, reqs := range s.requests {
		n := 0
		for _, req := range reqs {
			timestamp := time.UnixMilli(req.Timestamp)
			if timestamp.After(expirationThreshold) {
				reqs[n] = req
				n++
			}
		}

		for i := n; i < len(reqs); i++ {
			reqs[i] = models.Request{}
		}

		if n == 0 {
			delete(s.requests, origin)
		} else {
			s.requests[origin] = reqs[:n]
		}
	}
}

func sortByTimestampAsc(requests []models.Request) {
	n := len(requests)
	for i := 0; i < n; i++ {
		for j := 0; j < n-i-1; j++ {
			if requests[j].Timestamp > requests[j+1].Timestamp {
				requests[j], requests[j+1] = requests[j+1], requests[j]
			}
		}
	}
}
