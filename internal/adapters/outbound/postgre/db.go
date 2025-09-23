package postgre

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"sub-aggregator/internal/models"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type PostgresDB struct {
	db *sql.DB
}

func (p *PostgresDB) Close() {
	if err := p.db.Close(); err != nil {
		log.Printf("Error closing the database connection: %v", err)
	}
}

func NewPostgresDB(ctx context.Context, cfg string) (*PostgresDB, error) {
	db, err := sql.Open("pgx", cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}

	return &PostgresDB{
		db: db,
	}, nil
}

func (conn *PostgresDB) GetSubs(ctx context.Context) ([]models.Subscription, error) {
	rows, err := conn.db.QueryContext(ctx,
		`SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []models.Subscription
	for rows.Next() {
		var sub models.Subscription
		var endDate sql.NullTime
		if err := rows.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &endDate); err != nil {
			return nil, err
		}
		if endDate.Valid {
			sub.EndDate = &endDate.Time
		} else {
			sub.EndDate = nil
		}
		subs = append(subs, sub)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return subs, nil
}

func (conn *PostgresDB) GetSub(ctx context.Context, id uuid.UUID) (models.Subscription, error) {
	var sub models.Subscription
	var endDate sql.NullTime
	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE id = $1`
	err := conn.db.QueryRowContext(ctx, query, id).
		Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &endDate)
	if err != nil {
		return sub, err
	}
	if endDate.Valid {
		sub.EndDate = &endDate.Time
	}
	return sub, nil
}

func (conn *PostgresDB) CreateSub(ctx context.Context, sub models.Subscription) error {
	_, err := conn.db.ExecContext(ctx,
		`INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		sub.ID,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
	)
	return err
}

func (conn *PostgresDB) UpdateSub(ctx context.Context, sub models.Subscription) error {
	_, err := conn.db.ExecContext(ctx,
		`UPDATE subscriptions SET service_name=$1, price=$2, user_id=$3, start_date=$4, end_date=$5 WHERE id=$6`,
		sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate, sub.ID,
	)
	return err
}

func (conn *PostgresDB) DeleteSub(ctx context.Context, id uuid.UUID) error {
	_, err := conn.db.ExecContext(ctx, `DELETE FROM subscriptions WHERE id=$1`, id)
	return err
}

func (conn *PostgresDB) GetSubsTotalPrice(ctx context.Context, userID *string, serviceName *string, from, to *string) (int, error) {
	query := `SELECT COALESCE(SUM(price), 0) FROM subscriptions WHERE 1=1`
	args := []interface{}{}
	idx := 1

	if userID != nil {
		query += fmt.Sprintf(" AND user_id=$%d", idx)
		args = append(args, *userID)
		idx++
	}
	if serviceName != nil {
		query += fmt.Sprintf(" AND service_name=$%d", idx)
		args = append(args, *serviceName)
		idx++
	}
	if from != nil {
		query += fmt.Sprintf(" AND start_date >= $%d", idx)
		args = append(args, *from)
		idx++
	}
	if to != nil {
		query += fmt.Sprintf(" AND (end_date IS NULL OR end_date <= $%d)", idx)
		args = append(args, *to)
		idx++
	}
	var sum int
	err := conn.db.QueryRowContext(ctx, query, args...).Scan(&sum)
	return sum, err
}
