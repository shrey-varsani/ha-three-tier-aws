package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ha-three-tier-aws/backend/internal/apperror"
	"github.com/ha-three-tier-aws/backend/internal/model"
	"github.com/ha-three-tier-aws/backend/internal/repository"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

// ItemService encapsulates business rules and validation for items.
type ItemService interface {
	Create(ctx context.Context, req model.CreateItemRequest) (*model.Item, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.Item, error)
	List(ctx context.Context, filter model.ListItemsFilter) (*model.ListItemsResponse, error)
	Update(ctx context.Context, id uuid.UUID, req model.UpdateItemRequest) (*model.Item, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type itemService struct {
	repo repository.ItemRepository
}

// NewItemService creates a stateless ItemService backed by the given repository.
func NewItemService(repo repository.ItemRepository) ItemService {
	return &itemService{repo: repo}
}

func (s *itemService) Create(ctx context.Context, req model.CreateItemRequest) (*model.Item, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, apperror.BadRequest("validation failed", map[string]string{
			"name": "must not be empty or whitespace",
		})
	}

	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = model.ItemStatusActive
	}

	now := time.Now().UTC()
	item := &model.Item{
		ID:          uuid.New(),
		Name:        name,
		Description: strings.TrimSpace(req.Description),
		Status:      status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Create(ctx, item); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *itemService) GetByID(ctx context.Context, id uuid.UUID) (*model.Item, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *itemService) List(ctx context.Context, filter model.ListItemsFilter) (*model.ListItemsResponse, error) {
	if filter.Limit <= 0 {
		filter.Limit = defaultListLimit
	} else if filter.Limit > maxListLimit {
		filter.Limit = maxListLimit
	}

	if filter.Offset < 0 {
		filter.Offset = 0
	}

	filter.Status = strings.TrimSpace(filter.Status)
	if filter.Status != "" && !isValidStatus(filter.Status) {
		return nil, apperror.BadRequest("validation failed", map[string]string{
			"status": "must be one of: pending, active, completed",
		})
	}

	items, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	return &model.ListItemsResponse{
		Items:  items,
		Total:  total,
		Limit:  filter.Limit,
		Offset: filter.Offset,
	}, nil
}

func (s *itemService) Update(ctx context.Context, id uuid.UUID, req model.UpdateItemRequest) (*model.Item, error) {
	if req.Name == nil && req.Description == nil && req.Status == nil {
		return nil, apperror.BadRequest("at least one field (name, description, status) must be provided", nil)
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if trimmed == "" {
			return nil, apperror.BadRequest("validation failed", map[string]string{
				"name": "must not be empty or whitespace",
			})
		}
		existing.Name = trimmed
	}

	if req.Description != nil {
		existing.Description = strings.TrimSpace(*req.Description)
	}

	if req.Status != nil {
		existing.Status = strings.TrimSpace(*req.Status)
	}

	existing.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}

	return existing, nil
}

func (s *itemService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func isValidStatus(status string) bool {
	switch status {
	case model.ItemStatusPending, model.ItemStatusActive, model.ItemStatusCompleted:
		return true
	default:
		return false
	}
}
