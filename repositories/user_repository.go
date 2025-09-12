package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/wb-go/wbf/dbpg"

	"base/structs"
)


type UserRepository struct {
	db *dbpg.DB
}


func NewUserRepository(db *dbpg.DB) *UserRepository {
	return &UserRepository{db: db}
}


func (r *UserRepository) Create(ctx context.Context, user *structs.User) error {
	user.ID = uuid.New().String()
	user.CreatedAt = time.Now().UTC()
	user.UpdatedAt = time.Now().UTC()

	query := `
		INSERT INTO users (id, email, name, phone, telegram_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.Master.ExecContext(ctx, query,
		user.ID, user.Email, user.Name, user.Phone, user.TelegramID,
		user.CreatedAt, user.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}


func (r *UserRepository) GetByID(ctx context.Context, id string) (*structs.User, error) {
	query := `
		SELECT id, email, name, phone, telegram_id, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var user structs.User
	row := r.db.Master.QueryRowContext(ctx, query, id)
	err := row.Scan(&user.ID, &user.Email, &user.Name, &user.Phone, &user.TelegramID,
		&user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}


func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*structs.User, error) {
	query := `
		SELECT id, email, name, phone, telegram_id, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	var user structs.User
	row := r.db.Master.QueryRowContext(ctx, query, email)
	err := row.Scan(&user.ID, &user.Email, &user.Name, &user.Phone, &user.TelegramID,
		&user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return &user, nil
}


func (r *UserRepository) Update(ctx context.Context, user *structs.User) error {
	user.UpdatedAt = time.Now().UTC()

	query := `
		UPDATE users
		SET name = $1, phone = $2, telegram_id = $3, updated_at = $4
		WHERE id = $5
	`

	_, err := r.db.Master.ExecContext(ctx, query,
		user.Name, user.Phone, user.TelegramID, user.UpdatedAt, user.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}


func (r *UserRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM users WHERE id = $1`

	_, err := r.db.Master.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}


func (r *UserRepository) List(ctx context.Context, limit, offset int) ([]*structs.User, int, error) {

	var total int
	countQuery := `SELECT COUNT(*) FROM users`
	row := r.db.Master.QueryRowContext(ctx, countQuery)
	if err := row.Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count users: %w", err)
	}


	query := `
		SELECT id, email, name, phone, telegram_id, created_at, updated_at
		FROM users
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Master.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []*structs.User
	for rows.Next() {
		var user structs.User
		if err := rows.Scan(&user.ID, &user.Email, &user.Name, &user.Phone, &user.TelegramID,
			&user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, &user)
	}

	return users, total, nil
}
