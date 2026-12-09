package model

import (
	"time"

	"github.com/google/uuid"
)

// Item statuses supported by the domain model.
const (
	ItemStatusPending   = "pending"
	ItemStatusActive    = "active"
	ItemStatusCompleted = "completed"
)

// Item represents a persisted resource managed by the application tier.
type Item struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateItemRequest defines the validated payload for creating an item.
type CreateItemRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=120"`
	Description string `json:"description" binding:"max=1000"`
	Status      string `json:"status" binding:"omitempty,oneof=pending active completed"`
}

// UpdateItemRequest defines the validated payload for updating an item.
type UpdateItemRequest struct {
	Name        *string `json:"name" binding:"omitempty,min=1,max=120"`
	Description *string `json:"description" binding:"omitempty,max=1000"`
	Status      *string `json:"status" binding:"omitempty,oneof=pending active completed"`
}

// ListItemsFilter holds pagination and optional filtering parameters.
type ListItemsFilter struct {
	Limit  int
	Offset int
	Status string
}

// ListItemsResponse wraps paginated items with metadata.
type ListItemsResponse struct {
	Items  []Item `json:"items"`
	Total  int64  `json:"total"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}

// Attachment represents file metadata linked to an Item (prepared for object storage integration).
type Attachment struct {
	ID          uuid.UUID `json:"id"`
	ItemID      uuid.UUID `json:"item_id"`
	Filename    string    `json:"filename"`
	ContentType string    `json:"content_type"`
	SizeBytes   int64     `json:"size_bytes"`
	StorageKey  string    `json:"storage_key"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateAttachmentRequest defines the payload for registering an item attachment.
type CreateAttachmentRequest struct {
	Filename    string `json:"filename" binding:"required,min=1,max=255"`
	ContentType string `json:"content_type" binding:"required,min=1,max=120"`
	SizeBytes   int64  `json:"size_bytes" binding:"gte=0"`
	StorageKey  string `json:"storage_key" binding:"required,min=1"`
}
