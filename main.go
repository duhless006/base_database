package main

import (
	"fmt"
	"nillchan_sql/http_server"
)

// 	"context"
// 	"fmt"
// 	"nillchan_sql/postgres"
// 	"nillchan_sql/simple_sql"

func main() {

	fmt.Println("start http server...")

	err := http_server.StartServer()
	if err != nil {
		fmt.Println("error start server", err)
		return
	} else {
		fmt.Println("server starting.")
	}

	// ctx := context.Background()
	// conn, err := postgres.CheckConnection(ctx)
	// if err != nil {
	// 	fmt.Println("error connection database", err)
	// 	return
	// }
	// if err := conn.Ping(ctx); err != nil {
	// 	fmt.Println("no signal")
	// 	return
	// }
	// fmt.Println("connection database completed")

	// if err := simple_sql.CreatedTable(ctx, conn); err != nil {
	// 	fmt.Println("error create table", err)
	// 	return
	// }
	// fmt.Println("create table in database")

	// if err := simple_sql.InsertRow(
	// 	ctx,
	// 	conn,
	// 	"work in park",
	// 	"clear street",
	// 	false,
	// 	time.Now(),
	// ); err != nil {
	// 	fmt.Println("error insert table", err)
	// 	return
	// }
	// fmt.Println("insert table complete")

	// if err := simple_sql.UpdateTable(ctx, conn); err != nil {
	// 	fmt.Println("error change data", err)
	// 	return
	// }
	// fmt.Println("change data")

	// // if err := simple_sql.DeleteRow(ctx, conn); err != nil {
	// // 	fmt.Println("error delete row", err)
	// // 	return
	// // }
	// // fmt.Println("delete completed")
	// tasks, err := simple_sql.SelectRow(ctx, conn)
	// if err != nil {
	// 	fmt.Println("error rows", err)
	// 	return
	// }
	// fmt.Println(tasks)

}
