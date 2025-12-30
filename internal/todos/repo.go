package todos

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) Create(ctx context.Context, t *Todo) error {
	const q = `INSERT INTO todos (id, title, done) VALUES ($1, $2, $3) RETURNING created_at`
	return r.pool.QueryRow(ctx, q, t.ID, t.Title, t.Done).Scan(&t.CreatedAt)
}

func (r *Repo) List(ctx context.Context) ([]Todo, error) {
	const q = `SELECT * FROM todos ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Todo
	for rows.Next() {
		var t Todo
		if err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *Repo) Get(ctx context.Context, id string) (Todo, error) {
	const q = `SELECT id, title, done, created_at FROM todos WHERE id=$1`
	var t Todo
	if err := r.pool.QueryRow(ctx, q, id).Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt); err != nil {
		return Todo{}, ErrNotFound
	}
	return t, nil
}

func (r *Repo) Update(ctx context.Context, id string, title *string, done *bool) (Todo, error) {
	// Update with COALESCE
	const q = `
	UPDATE todos 
	SET title = COALESCE($2, title), done = COALESCE($3, done)
	WHERE id = $1
	RETURNING id, title, done, created_at`
	var t Todo
	if err := r.pool.QueryRow(ctx, q, id, title, done).Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt); err != nil {
		return Todo{}, ErrNotFound
	}
	return t, nil
}

func (r *Repo) Delete(ctx context.Context, id string) error {
	const q = `DELETE FROM todos WHERE id=$1`
	ct, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}