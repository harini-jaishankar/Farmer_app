package workers

import (
	"log"

	"github.com/akshayrawat/Farmer_App/queue"
)

// Subscriber hooks into queue.Subscribe and registers handlers used by workers.
// Use this to bind domain handlers to topics (e.g., "order.created", "payment.succeeded").
func SubscriberSetup() {
	// Example: when an order is created, handle aggregation
	queue.Subscribe("order.created", func(payload []byte) error {
		// payload could be a JSON containing order id
		// For now simply log and return nil
		log.Printf("[queue] received order.created payload: %s", string(payload))
		// TODO: decode payload and call aggregation service
		return nil
	})

	// Example: payment events
	queue.Subscribe("payment.succeeded", func(payload []byte) error {
		log.Printf("[queue] received payment.succeeded payload: %s", string(payload))
		// TODO: record payment, trigger payout scheduling
		return nil
	})
}
