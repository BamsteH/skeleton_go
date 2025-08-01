package repository

import (
	"context"
	"database/sql"
	"fmt"
	"skeleton/internal/database"
	"skeleton/internal/model"
)

type UserRepository struct {
	db database.Database
}

func NewUserRepository(db database.Database) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) SaveUser(ctx context.Context, user *model.User) error {
	db, ok := r.db.(*database.Service)
	if !ok {
		return fmt.Errorf("invalid database implementation")
	}

	query := `
		INSERT INTO users (id, name, email)
		VALUES ($1, $2, $3)
	`
	_, err := db.Db.ExecContext(ctx, query, user.ID, user.Name, user.Email)
	if err != nil {
		return fmt.Errorf("failed to save user: %w", err)
	}
	return nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id int64) (*model.User, error) {
	db, ok := r.db.(*database.Service)
	if !ok {
		return nil, fmt.Errorf("invalid database implementation")
	}

	query := `
		SELECT id, name, email
		FROM users
		WHERE id = $1
	`
	user := &model.User{}
	err := db.Db.QueryRowContext(ctx, query, id).Scan(&user.ID, &user.Name, &user.Email)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user with id %d not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}

func (r *UserRepository) UpdateUser(ctx context.Context, user *model.User) error {
	db, ok := r.db.(*database.Service)
	if !ok {
		return fmt.Errorf("invalid database implementation")
	}

	query := `
		UPDATE users
		SET name = $2, email = $3
		WHERE id = $1
	`
	result, err := db.Db.ExecContext(ctx, query, user.ID, user.Name, user.Email)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("user with id %d not found", user.ID)
	}
	return nil
}

func (r *UserRepository) DeleteUser(ctx context.Context, id int64) error {
	db, ok := r.db.(*database.Service)
	if !ok {
		return fmt.Errorf("invalid database implementation")
	}

	query := `
		DELETE FROM users
		WHERE id = $1
	`
	result, err := db.Db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("user with id %d not found", id)
	}
	return nil
}
