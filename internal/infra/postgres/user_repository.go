package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID             uuid.UUID
	TelegramUserID int64
	Username       string
	FirstName      string
	LastName       string
}

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) GetOrCreateByTelegramID(ctx context.Context, telegramUserID int64, username, firstName, lastName string) (*User, error) {
	id := uuid.New()
	row := r.pool.QueryRow(ctx, `
		INSERT INTO users (id, telegram_user_id, username, first_name, last_name)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (telegram_user_id) DO UPDATE SET
			username = EXCLUDED.username,
			first_name = EXCLUDED.first_name,
			last_name = EXCLUDED.last_name,
			updated_at = now()
		RETURNING id, telegram_user_id, username, first_name, last_name
	`, id, telegramUserID, username, firstName, lastName)

	var user User
	if err := row.Scan(&user.ID, &user.TelegramUserID, &user.Username, &user.FirstName, &user.LastName); err != nil {
		return nil, fmt.Errorf("get or create telegram user: %w", err)
	}
	return &user, nil
}
