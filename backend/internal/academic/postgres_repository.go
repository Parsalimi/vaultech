package academic

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"vaultech/internal/httpapi"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) ListUniversities(ctx context.Context, page httpapi.Page) ([]University, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM universities WHERE active = TRUE`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, name, country, city, active
		FROM universities
		WHERE active = TRUE
		ORDER BY name, id
		LIMIT $1 OFFSET $2`, page.Limit, page.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	universities := make([]University, 0, page.Limit)
	for rows.Next() {
		var university University
		if err := rows.Scan(&university.ID, &university.Name, &university.Country, &university.City, &university.Active); err != nil {
			return nil, 0, err
		}
		universities = append(universities, university)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return universities, total, nil
}

func (r *PostgresRepository) GetUniversity(ctx context.Context, id int64) (University, error) {
	var university University
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, country, city, active
		FROM universities
		WHERE id = $1 AND active = TRUE`, id).
		Scan(&university.ID, &university.Name, &university.Country, &university.City, &university.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return University{}, ErrNotFound
	}
	if err != nil {
		return University{}, err
	}
	return university, nil
}
