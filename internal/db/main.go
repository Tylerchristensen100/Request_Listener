package db

import (
	"time"

	"github.com/tylerchristensen100/request_listener/internal/broadcast"
	"github.com/tylerchristensen100/request_listener/internal/models"
)

var requestsDb = requestStore{}

func SaveRequest(r models.Request) error {
	if !r.Valid() {
		return ErrInvalidRequest
	}
	requestsDb.mu.Lock()
	defer requestsDb.mu.Unlock()

	reqs := requestsDb.requests[r.Origin]
	if len(reqs) >= 500 {

		reqs = reqs[1:]
	}

	requestsDb.requests[r.Origin] = append(reqs, r)

	broadcast.RequestsBroadcaster.Publish(r)
	return nil
}

func Snapshot(origin string) []models.Request {
	requestsDb.mu.RLock()
	defer requestsDb.mu.RUnlock()

	var out []models.Request

	copy(out, requestsDb.requests[origin])

	sortByTimestampAsc(out)
	return out
}

func init() {
	requestsDb = *newRequestStore(1 * time.Hour) // 1 hour TTL
}
