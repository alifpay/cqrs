package deal

import "github.com/google/uuid"

const (
	EventDealCreated = "DealCreated"
	EventDealWon     = "DealWon"
	EventDealLost    = "DealLost"
)

type DealCreatedData struct {
	CustomerID uuid.UUID `json:"customer_id"`
	Name       string    `json:"name"`
	Amount     float64   `json:"amount"`
}

type DealWonData struct{}

type DealLostData struct {
	Reason string `json:"reason"`
}
