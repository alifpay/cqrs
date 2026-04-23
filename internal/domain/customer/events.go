package customer

const (
	EventCustomerCreated  = "CustomerCreated"
	EventKYCCompleted     = "KYCCompleted"
	EventDocsVerified     = "DocsVerified"
	EventAccountCreated   = "AccountCreated"
	EventCustomerActivated = "CustomerActivated"
)

type CustomerCreatedData struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

type KYCCompletedData struct {
	Score int `json:"score"`
}

type DocsVerifiedData struct {
	DocumentID string `json:"document_id"`
}

type AccountCreatedData struct {
	AccountNumber string `json:"account_number"`
}

type CustomerActivatedData struct{}
