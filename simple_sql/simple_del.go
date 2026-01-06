package simple_sql

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func DeleteRow(ctx context.Context, conn *pgx.Conn, taskID []int) error {
	sqlQuery := `
	DELETE FROM tasks
	WHERE id = ANY($2);
	`
	_, err := conn.Exec(ctx, sqlQuery, taskID)

	return err
}
