package tools

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrToolNotFound = errors.New("tool not found")

type Repository interface {
	List(ctx context.Context, tag string, search string) ([]Tool, error)
	Create(ctx context.Context, req CreateToolRequest) (*Tool, error)
	Delete(ctx context.Context, id int) error
}

type postgresRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &postgresRepository{pool: pool}
}

func (r *postgresRepository) List(ctx context.Context, tag string, search string) ([]Tool, error) {
	query := `
		SELECT id, title, link, description, tags
		FROM tools
		WHERE ($1 = '' OR $1 = ANY(tags))
		  AND ($2 = '' OR (
		    title ILIKE '%' || $2 || '%' OR
		    description ILIKE '%' || $2 || '%' OR
		    EXISTS (
		      SELECT 1 FROM unnest(tags) tag_elem WHERE tag_elem ILIKE '%' || $2 || '%'
		    )
		  ))
		ORDER BY id ASC
	`

	rows, err := r.pool.Query(ctx, query, tag, search)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	toolsList := make([]Tool, 0)
	for rows.Next() {
		var t Tool
		if err := rows.Scan(&t.ID, &t.Title, &t.Link, &t.Description, &t.Tags); err != nil {
			return nil, err
		}
		toolsList = append(toolsList, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return toolsList, nil
}

func (r *postgresRepository) Create(ctx context.Context, req CreateToolRequest) (*Tool, error) {
	query := `
		INSERT INTO tools (title, link, description, tags)
		VALUES ($1, $2, $3, $4)
		RETURNING id, title, link, description, tags
	`

	var t Tool
	err := r.pool.QueryRow(ctx, query, req.Title, req.Link, req.Description, req.Tags).Scan(
		&t.ID, &t.Title, &t.Link, &t.Description, &t.Tags,
	)

	if err != nil {
		return nil, err
	}

	return &t, nil
}

func (r *postgresRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM tools WHERE id = $1`

	commandTag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return ErrToolNotFound
	}

	return nil
}
