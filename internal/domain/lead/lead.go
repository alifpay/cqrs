package lead

import (
	"encoding/json"
	"fmt"

	"github.com/alifpay/cqrs/internal/domain"
	"github.com/google/uuid"
)

type Status string

const (
	StatusNew          Status = "new"
	StatusQualified    Status = "qualified"
	StatusConverted    Status = "converted"
	StatusDisqualified Status = "disqualified"
)

const AggregateType = "Lead"

type Lead struct {
	domain.AggregateRoot
	FullName string
	Email    string
	Phone    string
	Source   string
	Status   Status
}

func NewLead(cmd CaptureLead) (*Lead, error) {
	if cmd.FullName == "" {
		return nil, fmt.Errorf("full_name is required")
	}
	if cmd.Email == "" {
		return nil, fmt.Errorf("email is required")
	}

	l := &Lead{}
	l.ID = uuid.New()

	e, err := domain.NewEvent(l.ID, AggregateType, EventLeadCaptured, 1, LeadCapturedData{
		FullName: cmd.FullName,
		Email:    cmd.Email,
		Phone:    cmd.Phone,
		Source:   cmd.Source,
	})
	if err != nil {
		return nil, err
	}
	l.apply(e)
	l.TrackChange(e)
	return l, nil
}

func (l *Lead) Qualify() error {
	if l.Status != StatusNew {
		return fmt.Errorf("lead must be in new status, got %s", l.Status)
	}
	e, err := domain.NewEvent(l.ID, AggregateType, EventLeadQualified, l.Version+1, LeadQualifiedData{})
	if err != nil {
		return err
	}
	l.apply(e)
	l.TrackChange(e)
	return nil
}

func (l *Lead) Convert(customerID uuid.UUID) error {
	if l.Status != StatusQualified {
		return fmt.Errorf("lead must be qualified, got %s", l.Status)
	}
	e, err := domain.NewEvent(l.ID, AggregateType, EventLeadConverted, l.Version+1, LeadConvertedData{
		CustomerID: customerID.String(),
	})
	if err != nil {
		return err
	}
	l.apply(e)
	l.TrackChange(e)
	return nil
}

func (l *Lead) Disqualify(reason string) error {
	if l.Status == StatusConverted || l.Status == StatusDisqualified {
		return fmt.Errorf("lead cannot be disqualified from %s status", l.Status)
	}
	e, err := domain.NewEvent(l.ID, AggregateType, EventLeadDisqualified, l.Version+1, LeadDisqualifiedData{
		Reason: reason,
	})
	if err != nil {
		return err
	}
	l.apply(e)
	l.TrackChange(e)
	return nil
}

func (l *Lead) apply(e domain.Event) {
	switch e.EventType {
	case EventLeadCaptured:
		var d LeadCapturedData
		json.Unmarshal(e.Data, &d)
		l.FullName = d.FullName
		l.Email = d.Email
		l.Phone = d.Phone
		l.Source = d.Source
		l.Status = StatusNew
	case EventLeadQualified:
		l.Status = StatusQualified
	case EventLeadConverted:
		l.Status = StatusConverted
	case EventLeadDisqualified:
		l.Status = StatusDisqualified
	}
}

func LoadFromHistory(events []domain.Event) *Lead {
	l := &Lead{}
	for _, e := range events {
		l.apply(e)
		l.ID = e.AggregateID
		l.Version = e.Version
	}
	return l
}
