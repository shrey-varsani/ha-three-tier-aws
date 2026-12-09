package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/ha-three-tier-aws/backend/internal/apperror"
	"github.com/ha-three-tier-aws/backend/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ItemRepository defines persistence operations for items.
type ItemRepository interface {
	Create(ctx context.Context, item *model.Item) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Item, error)
	List(ctx context.Context, filter model.ListItemsFilter) ([]model.Item, int64, error)
	Update(ctx context.Context, item *model.Item) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// PostgresItemRepository implements ItemRepository backed by PostgreSQL.
type PostgresItemRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresItemRepository constructs a PostgreSQL-backed ItemRepository.
func NewPostgresItemRepository(pool *pgxpool.Pool) *PostgresItemRepository {
	return &PostgresItemRepository{pool: pool}
}

// Create inserts a new item record into PostgreSQL.
func (r *PostgresItemRepository) Create(ctx context.Context, item *model.Item) error {
	const query = `
		INSERT INTO items (id, name, description, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := r.pool.Exec(ctx, query,
		item.ID,
		item.Name,
		item.Description,
		item.Status,
		item.CreatedAt,
		item.UpdatedAt,
	)
	if err != nil {
		return apperror.Internal("failed to create item", err)
	}

	return nil
}

// GetByID fetches a single item by its UUID.
func (r *PostgresItemRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Item, error) {
	const query = `
		SELECT id, name, description, status, created_at, updated_at
		FROM items
		WHERE id = $1`

	var item model.Item
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.NotFound(fmt.Sprintf("item %s not found", id))
		}
		return nil, apperror.Internal("failed to fetch item", err)
	}

	return &item, nil
}

// List returns paginated items and the total matching row count.
func (r *PostgresItemRepository) List(ctx context.Context, filter model.ListItemsFilter) ([]model.Item, int64, error) {
	var (
		whereClauses []string
		args         []any
		argIdx       = 1
	)

	if filter.Status != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, filter.Status)
		argIdx++
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM items %s", whereSQL)
	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, apperror.Internal("failed to count items", err)
	}

	listQuery := fmt.Sprintf(`
		SELECT id, name, description, status, created_at, updated_at
		FROM items
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d`, whereSQL, argIdx, argIdx+1)

	listArgs := append(args, filter.Limit, filter.Offset)
	rows, err := r.pool.Query(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, apperror.Internal("failed to list items", err)
	}
	defer rows.Close()

	items := make([]model.Item, 0)
	for rows.Next() {
		var item model.Item
		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Description,
			&item.Status,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, 0, apperror.Internal("failed to scan item row", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, apperror.Internal("failed while iterating item rows", err)
	}

	return items, total, nil
}

// Update persists modifications to an existing item.
func (r *PostgresItemRepository) Update(ctx context.Context, item *model.Item) error {
	const query = `
		UPDATE items
		SET name = $2, description = $3, status = $4, updated_at = $5
		WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query,
		item.ID,
		item.Name,
		item.Description,
		item.Status,
		item.UpdatedAt,
	)
	if err != nil {
		return apperror.Internal("failed to update item", err)
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound(fmt.Sprintf("item %s not found", item.ID))
	}

	return nil
}

// Delete removes an item by its UUID.
func (r *PostgresItemRepository) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `DELETE FROM items WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return apperror.Internal("failed to delete item", err)
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound(fmt.Sprintf("item %s not found", id))
	}

	return nil
}
