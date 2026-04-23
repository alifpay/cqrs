package customer

import "github.com/google/uuid"

type CreateCustomer struct {
	FullName string
	Email    string
	Phone    string
}

type CompleteKYC struct {
	CustomerID uuid.UUID
	Score      int
}

type VerifyDocuments struct {
	CustomerID uuid.UUID
	DocumentID string
}

type CreateAccount struct {
	CustomerID    uuid.UUID
	AccountNumber string
}

type ActivateCustomer struct {
	CustomerID uuid.UUID
}
