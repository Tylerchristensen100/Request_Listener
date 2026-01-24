package broadcast

import (
	"encoding/json"
	"log"
	"strings"
	"sync"

	"github.com/tylerchristensen100/request_listener/internal/models"
)

type Broadcaster struct {
	mu          sync.RWMutex
	subscribers map[chan models.Request]subscriber
	updates     chan models.Request
}

type subscriber struct {
	ch     chan models.Request
	origin string
}

var RequestsBroadcaster = NewBroadcaster()

func NewBroadcaster() *Broadcaster {
	b := &Broadcaster{
		subscribers: make(map[chan models.Request]subscriber),
		updates:     make(chan models.Request, 256),
	}
	go b.run()
	return b
}

func (b *Broadcaster) run() {
	for req := range b.updates {
		b.mu.RLock()
		for ch, sub := range b.subscribers {
			var requestOrigin string = req.Origin
			if strings.Contains(req.Origin, ":") {
				requestOrigin = req.Origin[:strings.Index(req.Origin, ":")]
			}
			if strings.EqualFold(sub.origin, requestOrigin) || strings.EqualFold(sub.origin, req.IPAddress) {

				select {
				case ch <- req:
				default:

				}
			}
		}
		b.mu.RUnlock()
	}
}

func (b *Broadcaster) Subscribe(domain string) chan models.Request {
	ch := make(chan models.Request, 64)
	b.mu.Lock()
	b.subscribers[ch] = subscriber{ch: ch, origin: domain}
	b.mu.Unlock()
	return ch
}

func (b *Broadcaster) Unsubscribe(ch chan models.Request) {
	b.mu.Lock()
	if _, ok := b.subscribers[ch]; ok {
		delete(b.subscribers, ch)
		close(ch)
	}
	b.mu.Unlock()
}

func (b *Broadcaster) Publish(req models.Request) {
	select {
	case b.updates <- req:
	default:
		log.Println("db: updates channel full, dropping request notification")
	}
}

var ErrInvalidRequest = ErrInvalid("invalid request")

type ErrInvalid string

func (e ErrInvalid) Error() string { return string(e) }

func ToJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
