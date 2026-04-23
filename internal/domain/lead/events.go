package lead

const (
	EventLeadCaptured     = "LeadCaptured"
	EventLeadQualified    = "LeadQualified"
	EventLeadConverted    = "LeadConverted"
	EventLeadDisqualified = "LeadDisqualified"
)

type LeadCapturedData struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Source   string `json:"source"`
}

type LeadQualifiedData struct{}

type LeadConvertedData struct {
	CustomerID string `json:"customer_id"`
}

type LeadDisqualifiedData struct {
	Reason string `json:"reason"`
}
