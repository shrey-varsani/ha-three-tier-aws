package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ha-three-tier-aws/internal/apperror"
	"github.com/ha-three-tier-aws/internal/config"
	"github.com/ha-three-tier-aws/internal/db"
	"github.com/ha-three-tier-aws/internal/handler"
	"github.com/ha-three-tier-aws/internal/model"
	"github.com/ha-three-tier-aws/internal/router"
	"github.com/ha-three-tier-aws/internal/service"
)

type mockHealthChecker struct {
	err error
}

func (m *mockHealthChecker) Check(_ context.Context) (db.PoolStatus, error) {
	if m.err != nil {
		return db.PoolStatus{Status: "down"}, m.err
	}
	return db.PoolStatus{Status: "up", MaxConns: 15}, nil
}

type memoryItemRepo struct {
	items map[uuid.UUID]model.Item
}

func newMemoryItemRepo() *memoryItemRepo {
	return &memoryItemRepo{items: make(map[uuid.UUID]model.Item)}
}

func (r *memoryItemRepo) Create(_ context.Context, item *model.Item) error {
	r.items[item.ID] = *item
	return nil
}

func (r *memoryItemRepo) GetByID(_ context.Context, id uuid.UUID) (*model.Item, error) {
	item, ok := r.items[id]
	if !ok {
		return nil, apperror.NotFound("item not found")
	}
	cp := item
	return &cp, nil
}

func (r *memoryItemRepo) List(_ context.Context, _ model.ListItemsFilter) ([]model.Item, int64, error) {
	res := make([]model.Item, 0, len(r.items))
	for _, it := range r.items {
		res = append(res, it)
	}
	return res, int64(len(res)), nil
}

func (r *memoryItemRepo) Update(_ context.Context, item *model.Item) error {
	if _, ok := r.items[item.ID]; !ok {
		return apperror.NotFound("item not found")
	}
	r.items[item.ID] = *item
	return nil
}

func (r *memoryItemRepo) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := r.items[id]; !ok {
		return apperror.NotFound("item not found")
	}
	delete(r.items, id)
	return nil
}

func newTestRouter(healthErr error) http.Handler {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	cfg := &config.Config{
		AppEnv:             "test",
		ServerPort:         "8080",
		InstanceID:         "api-test",
		CORSAllowedOrigins: []string{"*"},
		RequestTimeout:     5 * time.Second,
	}
	svc := service.NewItemService(newMemoryItemRepo())
	itemHandler := handler.NewItemHandler(svc, logger, cfg.InstanceID)
	healthHandler := handler.NewHealthHandlerWithChecker(&mockHealthChecker{err: healthErr}, cfg.InstanceID)
	return router.New(cfg, logger, healthHandler, itemHandler)
}

func TestHealthAndCORSHeaders(t *testing.T) {
	r := newTestRouter(nil)
	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /health/ready, got %d", rec.Code)
	}
	if rec.Header().Get("X-Instance-ID") != "api-test" {
		t.Errorf("expected X-Instance-ID header 'api-test', got %q", rec.Header().Get("X-Instance-ID"))
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("expected CORS Allow-Origin '*', got %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}

	rUnhealthy := newTestRouter(errors.New("db unreachable"))
	rec2 := httptest.NewRecorder()
	rUnhealthy.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if rec2.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when DB is down, got %d", rec2.Code)
	}

	recLive := httptest.NewRecorder()
	rUnhealthy.ServeHTTP(recLive, httptest.NewRequest(http.MethodGet, "/health/live", nil))
	if recLive.Code != http.StatusOK {
		t.Fatalf("expected 200 on /health/live even when DB is down, got %d", recLive.Code)
	}
}

func TestItemsCRUDFlowAndValidation(t *testing.T) {
	r := newTestRouter(nil)

	recBadID := httptest.NewRecorder()
	r.ServeHTTP(recBadID, httptest.NewRequest(http.MethodGet, "/api/v1/items/not-a-uuid", nil))
	if recBadID.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid UUID, got %d", recBadID.Code)
	}

	body := []byte(`{"name":"Database Replica","description":"WAL streaming check","status":"active"}`)
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/v1/items", bytes.NewReader(body))
	reqCreate.Header.Set("Content-Type", "application/json")
	recCreate := httptest.NewRecorder()
	r.ServeHTTP(recCreate, reqCreate)

	if recCreate.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create, got %d (%s)", recCreate.Code, recCreate.Body.String())
	}

	var createEnv struct {
		Data model.Item `json:"data"`
	}
	if err := json.Unmarshal(recCreate.Body.Bytes(), &createEnv); err != nil {
		t.Fatalf("unmarshal create response: %v", err)
	}
	id := createEnv.Data.ID.String()

	recGet := httptest.NewRecorder()
	r.ServeHTTP(recGet, httptest.NewRequest(http.MethodGet, "/api/v1/items/"+id, nil))
	if recGet.Code != http.StatusOK {
		t.Fatalf("expected 200 on get, got %d", recGet.Code)
	}

	updateBody := []byte(`{"status":"completed"}`)
	reqUpdate := httptest.NewRequest(http.MethodPut, "/api/v1/items/"+id, bytes.NewReader(updateBody))
	reqUpdate.Header.Set("Content-Type", "application/json")
	recUpdate := httptest.NewRecorder()
	r.ServeHTTP(recUpdate, reqUpdate)
	if recUpdate.Code != http.StatusOK {
		t.Fatalf("expected 200 on update, got %d", recUpdate.Code)
	}

	recList := httptest.NewRecorder()
	r.ServeHTTP(recList, httptest.NewRequest(http.MethodGet, "/api/v1/items", nil))
	if recList.Code != http.StatusOK {
		t.Fatalf("expected 200 on list, got %d", recList.Code)
	}

	recDel := httptest.NewRecorder()
	r.ServeHTTP(recDel, httptest.NewRequest(http.MethodDelete, "/api/v1/items/"+id, nil))
	if recDel.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on delete, got %d", recDel.Code)
	}

	recNotFound := httptest.NewRecorder()
	r.ServeHTTP(recNotFound, httptest.NewRequest(http.MethodGet, "/api/v1/items/"+id, nil))
	if recNotFound.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %d", recNotFound.Code)
	}
}
