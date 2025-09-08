initmigarate:
	migrate create -ext sql -dir database/migration -seq init_schema

create-netwrok:
	sudo docker network create virtual-server-network

postgres:
	sudo docker run --name postgres-virtual-server -p 5432:5432 -e POSTGRES_USER=root -e POSTGRES_PASSWORD=admin --net virtual-server-network -d postgres:latest 

postgres-start:
	sudo docker start postgres-virtual-server

postgres-stop:
	sudo docker stop postgres-virtual-server

createdb:
	sudo docker exec -it postgres-virtual-server createdb --username=root --owner=root virtual-server-db

dropdb:
	sudo docker exec -it postgres-virtual-server dropdb virtual-server-db

migrateup:
	migrate -path database/migration -database "postgres://root:admin@localhost:5432/virtual-server-db?sslmode=disable" -verbose up

migratedown:
	migrate -path database/migration -database "postgres://root:admin@localhost:5432/virtual-server-db?sslmode=disable" -verbose down

sqlc:
	sqlc generate

mock:
	mockgen -package mockdb -destination database/mock/store.go github.com/virtual_server/database/sqlc Store

build:
	sudo docker build -t server-maintain-service:latest .
