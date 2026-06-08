package company

import (
	"context"
	"errors"
	"strings"

	"log/slog"

	"github.com/MythCursorDev/xm-company-service/internal/apperror"
	"github.com/MythCursorDev/xm-company-service/internal/events"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service interface {
	Create(ctx context.Context, req CreateRequest) (*Company, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Company, error)
	Update(ctx context.Context, id uuid.UUID, req UpdateRequest) (*Company, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type service struct {
	repo     Repository
	producer events.Producer
}

func NewService(repo Repository, producer events.Producer) Service {
	return &service{repo: repo, producer: producer}
}

func (s *service) Create(ctx context.Context, req CreateRequest) (*Company, error) {
	if errs := validateCreate(req); len(errs) > 0 {
		return nil, errs
	}

	name := strings.TrimSpace(req.Name)
	exists, err := s.repo.ExistsByName(ctx, name, nil)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperror.ErrDuplicateName
	}

	company := &Company{
		ID:          uuid.New(),
		Name:        name,
		Description: req.Description,
		Employees:   *req.Employees,
		Registered:  *req.Registered,
		Type:        req.Type,
	}

	if err := s.repo.Create(ctx, company); err != nil {
		if isUniqueViolation(err) {
			return nil, apperror.ErrDuplicateName
		}
		return nil, err
	}

	s.publishEvent(ctx, events.CompanyCreated, company)

	return company, nil
}

func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*Company, error) {
	company, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if company == nil {
		return nil, apperror.ErrNotFound
	}
	return company, nil
}

func (s *service) Update(ctx context.Context, id uuid.UUID, req UpdateRequest) (*Company, error) {
	if errs := validateUpdate(req); len(errs) > 0 {
		return nil, errs
	}

	company, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if company == nil {
		return nil, apperror.ErrNotFound
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		exists, err := s.repo.ExistsByName(ctx, name, &id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, apperror.ErrDuplicateName
		}
		company.Name = name
	}
	if req.Description != nil {
		company.Description = req.Description
	}
	if req.Employees != nil {
		company.Employees = *req.Employees
	}
	if req.Registered != nil {
		company.Registered = *req.Registered
	}
	if req.Type != nil {
		company.Type = *req.Type
	}

	if err := s.repo.Update(ctx, company); err != nil {
		if isUniqueViolation(err) {
			return nil, apperror.ErrDuplicateName
		}
		return nil, err
	}

	s.publishEvent(ctx, events.CompanyUpdated, company)

	return company, nil
}

func (s *service) Delete(ctx context.Context, id uuid.UUID) error {
	company, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if company == nil {
		return apperror.ErrNotFound
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperror.ErrNotFound
		}
		return err
	}

	s.publishEvent(ctx, events.CompanyDeleted, company)

	return nil
}

func (s *service) publishEvent(ctx context.Context, name string, company *Company) {
	if s.producer == nil {
		return
	}

	if err := s.producer.Publish(ctx, events.Event{
		Name:    name,
		Payload: toEventPayload(company),
	}); err != nil {
		slog.ErrorContext(ctx, "failed to publish event",
			slog.String("event", name),
			slog.String("company_id", company.ID.String()),
			slog.Any("error", err),
		)
	}
}

func toEventPayload(company *Company) events.CompanyPayload {
	return events.CompanyPayload{
		ID:          company.ID.String(),
		Name:        company.Name,
		Description: company.Description,
		Employees:   company.Employees,
		Registered:  company.Registered,
		Type:        string(company.Type),
	}
}

func isUniqueViolation(err error) bool {
	return strings.Contains(err.Error(), "duplicate key") ||
		strings.Contains(err.Error(), "unique constraint")
}
