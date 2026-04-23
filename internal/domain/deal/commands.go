package deal

import "github.com/google/uuid"

type CreateDeal struct {
	CustomerID uuid.UUID
	Name       string
	Amount     float64
}

type WinDeal struct {
	DealID uuid.UUID
}

type LoseDeal struct {
	DealID uuid.UUID
	Reason string
}
