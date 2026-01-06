package simple_sql

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func InsertRow(
	ctx context.Context,
	conn *pgx.Conn,
	tasks TaskModel,
) error {
	sqlQuery := `
	INSERT INTO tasks (title, description, completed, created_at)
	VALUES ($1, $2, $3, $4);
	`
	_, err := conn.Exec(ctx, sqlQuery, tasks.Id, tasks.Title, tasks.Copmleted, tasks.CreatedAt, tasks.CompletedAt)

	return err
}
