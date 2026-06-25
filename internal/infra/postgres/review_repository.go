package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/k1raz/dictionary-tg/internal/domain/review"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

type ReviewRepository struct {
	pool *pgxpool.Pool
}

func NewReviewRepository(pool *pgxpool.Pool) *ReviewRepository {
	return &ReviewRepository{pool: pool}
}

func (r *ReviewRepository) Save(ctx context.Context, item review.ReviewItem) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO review_items (
			id, user_id, entity_id, entity_type, due_at, ease_factor, interval, repetitions, last_reviewed_at, reminder_sent_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (user_id, entity_type, entity_id) DO UPDATE SET
			due_at = EXCLUDED.due_at,
			ease_factor = EXCLUDED.ease_factor,
			interval = EXCLUDED.interval,
			repetitions = EXCLUDED.repetitions,
			last_reviewed_at = EXCLUDED.last_reviewed_at,
			reminder_sent_at = EXCLUDED.reminder_sent_at
	`, item.ID, item.UserID, item.EntityID, item.EntityType, item.DueAt, item.EaseFactor, item.Interval, item.Repetitions, item.LastReviewedAt, item.ReminderSentAt)
	if err != nil {
		return fmt.Errorf("save review item: %w", err)
	}
	return nil
}

func (r *ReviewRepository) GetDue(ctx context.Context, userID uuid.UUID, limit int) ([]review.ReviewItem, error) {
	if limit <= 0 {
		limit = 10
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, entity_id, entity_type, due_at, ease_factor, interval, repetitions, last_reviewed_at, reminder_sent_at
		FROM review_items
		WHERE user_id = $1 AND due_at <= now()
		ORDER BY due_at ASC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("get due review items: %w", err)
	}
	defer rows.Close()

	items := make([]review.ReviewItem, 0, limit)
	for rows.Next() {
		var item review.ReviewItem
		if err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.EntityID,
			&item.EntityType,
			&item.DueAt,
			&item.EaseFactor,
			&item.Interval,
			&item.Repetitions,
			&item.LastReviewedAt,
			&item.ReminderSentAt,
		); err != nil {
			return nil, fmt.Errorf("scan review item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate review items: %w", err)
	}
	return items, nil
}

func (r *ReviewRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]review.ReviewItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, entity_id, entity_type, due_at, ease_factor, interval, repetitions, last_reviewed_at, reminder_sent_at
		FROM review_items
		WHERE user_id = $1
		ORDER BY due_at ASC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list review items by user: %w", err)
	}
	defer rows.Close()

	items := make([]review.ReviewItem, 0)
	for rows.Next() {
		item, err := scanReviewItem(rows)
		if err != nil {
			return nil, fmt.Errorf("scan review item: %w", err)
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate review items: %w", err)
	}
	return items, nil
}

func (r *ReviewRepository) GetByIDForUser(ctx context.Context, userID, id uuid.UUID) (*review.ReviewItem, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, user_id, entity_id, entity_type, due_at, ease_factor, interval, repetitions, last_reviewed_at, reminder_sent_at
		FROM review_items
		WHERE user_id = $1 AND id = $2
	`, userID, id)

	item, err := scanReviewItem(row)
	if err != nil {
		return nil, fmt.Errorf("get review item by id: %w", err)
	}
	return item, nil
}

type reviewScanner interface {
	Scan(dest ...any) error
}

func scanReviewItem(row reviewScanner) (*review.ReviewItem, error) {
	var item review.ReviewItem
	if err := row.Scan(
		&item.ID,
		&item.UserID,
		&item.EntityID,
		&item.EntityType,
		&item.DueAt,
		&item.EaseFactor,
		&item.Interval,
		&item.Repetitions,
		&item.LastReviewedAt,
		&item.ReminderSentAt,
	); err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}
	return &item, nil
}

func (r *ReviewRepository) ListDueReminderUsers(ctx context.Context, limit int) ([]ports.DueReviewReminder, error) {
	if limit <= 0 {
		limit = 100
	}

	rows, err := r.pool.Query(ctx, `
		SELECT u.id, u.telegram_user_id, count(*)::int
		FROM review_items ri
		JOIN users u ON u.id = ri.user_id
		WHERE ri.due_at <= now()
			AND ri.entity_type = 'word_entry'
		GROUP BY u.id, u.telegram_user_id
		HAVING count(*) FILTER (WHERE ri.reminder_sent_at IS NULL) > 0
		ORDER BY min(ri.due_at) ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list due review reminder users: %w", err)
	}
	defer rows.Close()

	reminders := make([]ports.DueReviewReminder, 0, limit)
	for rows.Next() {
		var reminder ports.DueReviewReminder
		if err := rows.Scan(&reminder.UserID, &reminder.TelegramUserID, &reminder.DueCount); err != nil {
			return nil, fmt.Errorf("scan due review reminder user: %w", err)
		}
		reminders = append(reminders, reminder)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate due review reminder users: %w", err)
	}
	return reminders, nil
}

func (r *ReviewRepository) MarkDueRemindersSent(ctx context.Context, userID uuid.UUID, sentAt time.Time) error {
	if sentAt.IsZero() {
		sentAt = time.Now().UTC()
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE review_items
		SET reminder_sent_at = $2
		WHERE user_id = $1
			AND entity_type = 'word_entry'
			AND due_at <= now()
			AND reminder_sent_at IS NULL
	`, userID, sentAt.UTC())
	if err != nil {
		return fmt.Errorf("mark due review reminders sent: %w", err)
	}
	return nil
}
