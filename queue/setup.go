package queue

import (
	"errors"
	"sync"
)


type handlerFunc func(payload []byte) error

var (
	mu       sync.RWMutex
	topics   = map[string][]handlerFunc{}
	started  = false
	startMu  sync.Mutex
	ErrNoSubs = errors.New("no subscribers for topic")
)

// Init initializes the in-memory queue (no-op but kept for API consistency).
func Init() {
	startMu.Lock()
	defer startMu.Unlock()
	if started {
		return
	}
	topics = make(map[string][]handlerFunc)
	started = true
}
// PublishToQueue publishes a payload 
func PublishToQueue(topic string, payload []byte) error {
	mu.RLock()
	hs, ok := topics[topic]
	mu.RUnlock()
	if !ok || len(hs) == 0 {
		return ErrNoSubs
	}

	// deliver to handlers asynchronously
	for _, h := range hs {
		go func(h handlerFunc) {
			_ = h(payload) // handlers should log errors internally
		}(h)
	}
	return nil
}

// Subscribe registers a handler for a topic.
func SubscribetoQueue(topic string, h func([]byte) error) {
	mu.Lock()
	defer mu.Unlock()
	topics[topic] = append(topics[topic], handlerFunc(h))
}
