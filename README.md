## CREATE MIGRATIONS FILE
migrate create -ext sql -dir migrations -seq init

## MIGRATION UP/DOWN
migrate -path migrations -database "postgres://postgres:111@localhost:5432/postgres?sslmode=disable" up

migrate -path migrations -database "postgres://postgres:111@localhost:5432/postgres?sslmode=disable" down

## MIGRATION VERSION 
migrate -path migrations -database "postgres://postgres:111@localhost:5432/postgres?sslmode=disable" version


## .ENV //защищаем данные бд
connString := os.Getenv("conn_string")
pgx.Connect(ctx, connString)
**export conn_string=postgres://postgres:111@localhost:5432/postgres?sslmode=disable**

## docker volume
**мапим 2 директории** 
docker run --volume ./out:/app/out volumetest