package simple_sql

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func SelectRow(ctx context.Context, conn *pgx.Conn) ([]TaskModel, error) {
	sqlquery := `
	SELECT id, title, description, completed, created_at, completed_at
	FROM tasks
	ORDER BY id ASC
	`
	rows, err := conn.Query(ctx, sqlquery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tasks := make([]TaskModel, 0)

	for rows.Next() {
		var task TaskModel

		err := rows.Scan(
			&task.Id,
			&task.Title,
			&task.Description,
			&task.Copmleted,
			&task.CreatedAt,
			&task.CompletedAt,
		)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)

		PrintTable(task)
	}

	return tasks, nil

}

func PrintTable(task TaskModel) {
	fmt.Println("------------------------")
	fmt.Println("id:", task.Id)
	fmt.Println("title:", task.Title)
	fmt.Println("description:", task.Description)
	fmt.Println("completed:", task.Copmleted)
	fmt.Println("createdAt:", task.CreatedAt)
	fmt.Println("completedAt:", task.CompletedAt)

}
