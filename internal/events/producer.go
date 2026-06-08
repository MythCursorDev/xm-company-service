package events

import "context"

const (
	CompanyCreated = "company.created"
	CompanyUpdated = "company.updated"
	CompanyDeleted = "company.deleted"
)

type CompanyPayload struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Employees   int     `json:"employees"`
	Registered  bool    `json:"registered"`
	Type        string  `json:"type"`
}

type Event struct {
	Name    string         `json:"event"`
	Payload CompanyPayload `json:"payload"`
}

type Producer interface {
	Publish(ctx context.Context, event Event) error
}
