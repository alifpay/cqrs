package lead

import "github.com/google/uuid"

type CaptureLead struct {
	FullName string
	Email    string
	Phone    string
	Source   string
}

type QualifyLead struct {
	LeadID uuid.UUID
}

type ConvertLead struct {
	LeadID     uuid.UUID
	CustomerID uuid.UUID
}

type DisqualifyLead struct {
	LeadID uuid.UUID
	Reason string
}
