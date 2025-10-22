package workers

import (
	"log"
	"time"

	"github.com/akshayrawat/Farmer_App/services"
	"github.com/jmoiron/sqlx"
)

type Aggregator struct {
	DB *sqlx.DB
	AS *services.AggregationService
}

func NewAggregator(db *sqlx.DB) *Aggregator {
	return &Aggregator{
		DB: db,
		AS: services.NewAggregationService(db),
	}
}

func (a *Aggregator) Run(stop <-chan struct{}) {
	log.Println("aggregator worker started")
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			// poll for pending orders and aggregate (stub)
			// Example: find created orders and call a.AS.AggregateOrder
			// rows, _ := a.DB.Query("SELECT id FROM orders WHERE status='created' LIMIT 5")
			// for rows.Next() { ... }
		case <-stop:
			log.Println("aggregator worker stopping")
			return
		}
	}
}
