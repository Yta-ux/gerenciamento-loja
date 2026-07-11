package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yta-ux/gerenciamento-loja/model"
)

type clientRepository struct {
	db *pgxpool.Pool
}

func NewClientRepository(db *pgxpool.Pool) model.ClientRepository {
	return &clientRepository{db: db}
}

func (r *clientRepository) Create(ctx context.Context, c model.Client) error {
	query := `
		INSERT INTO clients (id, name, email, password_hash) 
		VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3, $4)
	`
	_, err := r.db.Exec(ctx, query, c.ID, c.Name, c.Email, c.PasswordHash)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	return nil
}

func (r *clientRepository) FindByID(ctx context.Context, id string) (model.Client, error) {
	query := `SELECT id, name, email, password_hash, created_at FROM clients WHERE id = $1`

	var c model.Client
	err := r.db.QueryRow(ctx, query, id).Scan(
		&c.ID,
		&c.Name,
		&c.Email,
		&c.PasswordHash,
		&c.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Client{}, model.ErrClientNotFound
		}
		return model.Client{}, fmt.Errorf("failed to find client by id: %w", err)
	}

	return c, nil
}

func (r *clientRepository) FindByEmail(ctx context.Context, email string) (model.Client, error) {
	query := `SELECT id, name, email, password_hash, created_at FROM clients WHERE email = $1`

	var c model.Client
	err := r.db.QueryRow(ctx, query, email).Scan(
		&c.ID,
		&c.Name,
		&c.Email,
		&c.PasswordHash,
		&c.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Client{}, model.ErrClientNotFound
		}
		return model.Client{}, fmt.Errorf("failed to find client by email: %w", err)
	}

	return c, nil
}

func (r *clientRepository) ListClients(ctx context.Context, limit int, offset int) ([]model.Client, error){
	query := `SELECT id, name, email, password_hash, created_at FROM clients LIMIT $1 OFFSET $2`
	
	rows, err := r.db.Query(ctx, query, limit, offset)

	if err != nil {
		return  nil, fmt.Errorf("failed to query clients: %w", err)
	}
	defer rows.Close()

	var clients []model.Client
	for rows.Next(){
		var c model.Client
		err := rows.Scan(
			&c.ID,
			&c.Name,
			&c.Email,
			&c.PasswordHash,
			&c.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan client: %w", err)
		}

		clients = append(clients, c)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error during row iteration: %w", err)
	}
	return clients, nil
}