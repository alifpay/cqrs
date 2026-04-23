package customer

import (
	"encoding/json"
	"fmt"

	"github.com/alifpay/cqrs/internal/domain"
	"github.com/google/uuid"
)

type Status string

const (
	StatusPending       Status = "pending"
	StatusKYCCompleted  Status = "kyc_completed"
	StatusDocsVerified  Status = "docs_verified"
	StatusAccountCreated Status = "account_created"
	StatusActive        Status = "active"
)

type Customer struct {
	domain.AggregateRoot
	FullName      string
	Email         string
	Phone         string
	Status        Status
	AccountNumber string
}

const AggregateType = "Customer"

func NewCustomer(cmd CreateCustomer) (*Customer, error) {
	if cmd.FullName == "" {
		return nil, fmt.Errorf("full_name is required")
	}
	if cmd.Email == "" {
		return nil, fmt.Errorf("email is required")
	}

	c := &Customer{}
	c.ID = uuid.New()

	e, err := domain.NewEvent(c.ID, AggregateType, EventCustomerCreated, 1, CustomerCreatedData{
		FullName: cmd.FullName,
		Email:    cmd.Email,
		Phone:    cmd.Phone,
	})
	if err != nil {
		return nil, err
	}
	c.apply(e)
	c.TrackChange(e)
	return c, nil
}

func (c *Customer) CompleteKYC(score int) error {
	if c.Status != StatusPending {
		return fmt.Errorf("customer must be in pending status, got %s", c.Status)
	}
	e, err := domain.NewEvent(c.ID, AggregateType, EventKYCCompleted, c.Version+1, KYCCompletedData{Score: score})
	if err != nil {
		return err
	}
	c.apply(e)
	c.TrackChange(e)
	return nil
}

func (c *Customer) VerifyDocuments(documentID string) error {
	if c.Status != StatusKYCCompleted {
		return fmt.Errorf("customer must have KYC completed, got %s", c.Status)
	}
	e, err := domain.NewEvent(c.ID, AggregateType, EventDocsVerified, c.Version+1, DocsVerifiedData{DocumentID: documentID})
	if err != nil {
		return err
	}
	c.apply(e)
	c.TrackChange(e)
	return nil
}

func (c *Customer) CreateAccount(accountNumber string) error {
	if c.Status != StatusDocsVerified {
		return fmt.Errorf("customer must have docs verified, got %s", c.Status)
	}
	e, err := domain.NewEvent(c.ID, AggregateType, EventAccountCreated, c.Version+1, AccountCreatedData{AccountNumber: accountNumber})
	if err != nil {
		return err
	}
	c.apply(e)
	c.TrackChange(e)
	return nil
}

func (c *Customer) Activate() error {
	if c.Status != StatusAccountCreated {
		return fmt.Errorf("customer must have account created, got %s", c.Status)
	}
	e, err := domain.NewEvent(c.ID, AggregateType, EventCustomerActivated, c.Version+1, CustomerActivatedData{})
	if err != nil {
		return err
	}
	c.apply(e)
	c.TrackChange(e)
	return nil
}

func (c *Customer) apply(e domain.Event) {
	switch e.EventType {
	case EventCustomerCreated:
		var d CustomerCreatedData
		json.Unmarshal(e.Data, &d)
		c.FullName = d.FullName
		c.Email = d.Email
		c.Phone = d.Phone
		c.Status = StatusPending
	case EventKYCCompleted:
		c.Status = StatusKYCCompleted
	case EventDocsVerified:
		c.Status = StatusDocsVerified
	case EventAccountCreated:
		var d AccountCreatedData
		json.Unmarshal(e.Data, &d)
		c.AccountNumber = d.AccountNumber
		c.Status = StatusAccountCreated
	case EventCustomerActivated:
		c.Status = StatusActive
	}
}

func LoadFromHistory(events []domain.Event) *Customer {
	c := &Customer{}
	for _, e := range events {
		c.apply(e)
		c.ID = e.AggregateID
		c.Version = e.Version
	}
	return c
}
