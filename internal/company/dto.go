package company

type CreateRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Employees   *int    `json:"employees"`
	Registered  *bool   `json:"registered"`
	Type        Type    `json:"type"`
}

type UpdateRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Employees   *int    `json:"employees"`
	Registered  *bool   `json:"registered"`
	Type        *Type   `json:"type"`
}

type ErrorResponse struct {
	Error  string       `json:"error,omitempty"`
	Errors []FieldError `json:"errors,omitempty"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}
