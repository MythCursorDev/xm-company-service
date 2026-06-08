package company

import (
	"strings"
	"unicode/utf8"

	"github.com/MythCursorDev/xm-company-service/internal/apperror"
)

const (
	maxNameLength        = 15
	maxDescriptionLength = 3000
)

func validateName(name string) *apperror.ValidationError {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return &apperror.ValidationError{Field: "name", Message: "name is required"}
	}
	if utf8.RuneCountInString(trimmed) > maxNameLength {
		return &apperror.ValidationError{Field: "name", Message: "name must be at most 15 characters"}
	}
	return nil
}

func validateDescription(description *string) *apperror.ValidationError {
	if description == nil {
		return nil
	}
	if utf8.RuneCountInString(*description) > maxDescriptionLength {
		return &apperror.ValidationError{Field: "description", Message: "description must be at most 3000 characters"}
	}
	return nil
}

func validateEmployees(employees *int, required bool) *apperror.ValidationError {
	if employees == nil {
		if required {
			return &apperror.ValidationError{Field: "employees", Message: "employees is required"}
		}
		return nil
	}
	if *employees < 0 {
		return &apperror.ValidationError{Field: "employees", Message: "employees must be a non-negative integer"}
	}
	return nil
}

func validateRegistered(registered *bool, required bool) *apperror.ValidationError {
	if registered == nil && required {
		return &apperror.ValidationError{Field: "registered", Message: "registered is required"}
	}
	return nil
}

func validateType(companyType *Type, required bool) *apperror.ValidationError {
	if companyType == nil {
		if required {
			return &apperror.ValidationError{Field: "type", Message: "type is required"}
		}
		return nil
	}
	if !IsValidType(*companyType) {
		return &apperror.ValidationError{
			Field:   "type",
			Message: "type must be one of: Corporations, NonProfit, Cooperative, Sole Proprietorship",
		}
	}
	return nil
}

func validateCreate(req CreateRequest) apperror.ValidationErrors {
	var errs apperror.ValidationErrors

	checks := []*apperror.ValidationError{
		validateName(req.Name),
		validateDescription(req.Description),
		validateEmployees(req.Employees, true),
		validateRegistered(req.Registered, true),
		validateType(&req.Type, true),
	}

	for _, err := range checks {
		if err != nil {
			errs = append(errs, *err)
		}
	}

	return errs
}

func validateUpdate(req UpdateRequest) apperror.ValidationErrors {
	var errs apperror.ValidationErrors

	if req.Name != nil {
		if err := validateName(*req.Name); err != nil {
			errs = append(errs, *err)
		}
	}
	if err := validateDescription(req.Description); err != nil {
		errs = append(errs, *err)
	}
	if err := validateEmployees(req.Employees, false); err != nil {
		errs = append(errs, *err)
	}
	if err := validateRegistered(req.Registered, false); err != nil {
		errs = append(errs, *err)
	}
	if req.Type != nil {
		if err := validateType(req.Type, false); err != nil {
			errs = append(errs, *err)
		}
	}

	return errs
}
