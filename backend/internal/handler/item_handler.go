package handler

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ha-three-tier-aws/backend/internal/apperror"
	"github.com/ha-three-tier-aws/backend/internal/model"
	"github.com/ha-three-tier-aws/backend/internal/service"
)

// ItemHandler exposes RESTful CRUD endpoints for items.
type ItemHandler struct {
	service    service.ItemService
	logger     *slog.Logger
	instanceID string
}

// NewItemHandler constructs an ItemHandler.
func NewItemHandler(svc service.ItemService, logger *slog.Logger, instanceID string) *ItemHandler {
	return &ItemHandler{
		service:    svc,
		logger:     logger,
		instanceID: instanceID,
	}
}

// Create handles POST /api/v1/items.
func (h *ItemHandler) Create(c *gin.Context) {
	var req model.CreateItemRequest
	if err := bindJSON(c, &req); err != nil {
		respondError(c, h.logger, h.instanceID, err)
		return
	}

	item, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		respondError(c, h.logger, h.instanceID, err)
		return
	}

	respondSuccess(c, http.StatusCreated, h.instanceID, item)
}

// List handles GET /api/v1/items.
func (h *ItemHandler) List(c *gin.Context) {
	limit, err := parseOptionalInt(c.Query("limit"))
	if err != nil {
		respondError(c, h.logger, h.instanceID, apperror.BadRequest("invalid limit query parameter", nil))
		return
	}

	offset, err := parseOptionalInt(c.Query("offset"))
	if err != nil {
		respondError(c, h.logger, h.instanceID, apperror.BadRequest("invalid offset query parameter", nil))
		return
	}

	filter := model.ListItemsFilter{
		Limit:  limit,
		Offset: offset,
		Status: c.Query("status"),
	}

	result, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		respondError(c, h.logger, h.instanceID, err)
		return
	}

	respondSuccess(c, http.StatusOK, h.instanceID, result)
}

// GetByID handles GET /api/v1/items/:id.
func (h *ItemHandler) GetByID(c *gin.Context) {
	id, err := parseUUIDParam(c.Param("id"))
	if err != nil {
		respondError(c, h.logger, h.instanceID, err)
		return
	}

	item, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		respondError(c, h.logger, h.instanceID, err)
		return
	}

	respondSuccess(c, http.StatusOK, h.instanceID, item)
}

// Update handles PUT /api/v1/items/:id.
func (h *ItemHandler) Update(c *gin.Context) {
	id, err := parseUUIDParam(c.Param("id"))
	if err != nil {
		respondError(c, h.logger, h.instanceID, err)
		return
	}

	var req model.UpdateItemRequest
	if err := bindJSON(c, &req); err != nil {
		respondError(c, h.logger, h.instanceID, err)
		return
	}

	item, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		respondError(c, h.logger, h.instanceID, err)
		return
	}

	respondSuccess(c, http.StatusOK, h.instanceID, item)
}

// Delete handles DELETE /api/v1/items/:id.
func (h *ItemHandler) Delete(c *gin.Context) {
	id, err := parseUUIDParam(c.Param("id"))
	if err != nil {
		respondError(c, h.logger, h.instanceID, err)
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		respondError(c, h.logger, h.instanceID, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func parseUUIDParam(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, apperror.BadRequest("invalid item id: must be a valid UUID", nil)
	}
	return id, nil
}

func parseOptionalInt(raw string) (int, error) {
	if raw == "" {
		return 0, nil
	}
	return strconv.Atoi(raw)
}
