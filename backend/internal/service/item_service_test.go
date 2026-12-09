package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/ha-three-tier-aws/backend/internal/apperror"
	"github.com/ha-three-tier-aws/backend/internal/model"
)

type stubItemRepo struct {
	items map[uuid.UUID]model.Item
}

func newStubItemRepo() *stubItemRepo {
	return &stubItemRepo{items: make(map[uuid.UUID]model.Item)}
}

func (r *stubItemRepo) Create(_ context.Context, item *model.Item) error {
	r.items[item.ID] = *item
	return nil
}

func (r *stubItemRepo) GetByID(_ context.Context, id uuid.UUID) (*model.Item, error) {
	item, ok := r.items[id]
	if !ok {
		return nil, apperror.NotFound("item not found")
	}
	copyItem := item
	return &copyItem, nil
}

func (r *stubItemRepo) List(_ context.Context, filter model.ListItemsFilter) ([]model.Item, int64, error) {
	result := make([]model.Item, 0, len(r.items))
	for _, item := range r.items {
		if filter.Status == "" || item.Status == filter.Status {
			result = append(result, item)
		}
	}
	return result, int64(len(result)), nil
}

func (r *stubItemRepo) Update(_ context.Context, item *model.Item) error {
	if _, ok := r.items[item.ID]; !ok {
		return apperror.NotFound("item not found")
	}
	r.items[item.ID] = *item
	return nil
}

func (r *stubItemRepo) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := r.items[id]; !ok {
		return apperror.NotFound("item not found")
	}
	delete(r.items, id)
	return nil
}

func TestItemServiceCRUD(t *testing.T) {
	ctx := context.Background()
	svc := NewItemService(newStubItemRepo())

	created, err := svc.Create(ctx, model.CreateItemRequest{
		Name:        "  First Item  ",
		Description: "  HA tier test  ",
	})
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if created.Name != "First Item" {
		t.Errorf("expected trimmed name 'First Item', got %q", created.Name)
	}
	if created.Status != model.ItemStatusActive {
		t.Errorf("expected default status 'active', got %q", created.Status)
	}

	fetched, err := svc.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetByID() unexpected error: %v", err)
	}
	if fetched.ID != created.ID {
		t.Errorf("expected ID %s, got %s", created.ID, fetched.ID)
	}

	newName := "Updated Item"
	newStatus := model.ItemStatusCompleted
	updated, err := svc.Update(ctx, created.ID, model.UpdateItemRequest{
		Name:   &newName,
		Status: &newStatus,
	})
	if err != nil {
		t.Fatalf("Update() unexpected error: %v", err)
	}
	if updated.Name != "Updated Item" || updated.Status != model.ItemStatusCompleted {
		t.Errorf("unexpected updated item: %+v", updated)
	}

	listResp, err := svc.List(ctx, model.ListItemsFilter{Limit: 500, Offset: -5})
	if err != nil {
		t.Fatalf("List() unexpected error: %v", err)
	}
	if listResp.Limit != maxListLimit || listResp.Offset != 0 {
		t.Errorf("expected clamped pagination (limit=%d, offset=0), got (%d, %d)", maxListLimit, listResp.Limit, listResp.Offset)
	}
	if listResp.Total != 1 {
		t.Errorf("expected total=1, got %d", listResp.Total)
	}

	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete() unexpected error: %v", err)
	}

	_, err = svc.GetByID(ctx, created.ID)
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.Code != apperror.CodeNotFound {
		t.Fatalf("expected NOT_FOUND error after delete, got %v", err)
	}
}

func TestItemServiceRejectsWhitespaceNameAndEmptyUpdate(t *testing.T) {
	ctx := context.Background()
	svc := NewItemService(newStubItemRepo())

	_, err := svc.Create(ctx, model.CreateItemRequest{Name: "   "})
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.Code != apperror.CodeInvalidInput {
		t.Fatalf("expected INVALID_INPUT error for blank name, got %v", err)
	}

	_, err = svc.Update(ctx, uuid.New(), model.UpdateItemRequest{})
	if !errors.As(err, &appErr) || appErr.Code != apperror.CodeInvalidInput {
		t.Fatalf("expected INVALID_INPUT error for empty update, got %v", err)
	}
}
