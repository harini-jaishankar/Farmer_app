package workers

import (
	"log"
	"time"

	"github.com/jmoiron/sqlx"
)

type PayoutWorker struct {
	DB *sqlx.DB
}

func NewPayoutWorker(db *sqlx.DB) *PayoutWorker {
	return &PayoutWorker{DB: db}
}

func (p *PayoutWorker) Run(stop <-chan struct{}) {
	log.Println("payout worker started")
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			// compute pending payouts, interact with payment provider
			// currently stub
		case <-stop:
			log.Println("payout worker stopping")
			return
		}
	}
}
