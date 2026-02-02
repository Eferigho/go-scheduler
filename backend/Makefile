.PHONY: build run migrate-up migrate-down proto-gen test clean db-create postgres-up

build:
	go build -o bin/scheduler ./cmd/scheduler

run: build
	./bin/scheduler

# Create the scheduler database (requires PostgreSQL running, e.g. docker-compose up -d postgres)
db-create:
	@PGPASSWORD=efe123@@ psql -U postgres -h localhost -p 5432 -tc "SELECT 1 FROM pg_database WHERE datname = 'scheduler'" | grep -q 1 || \
		PGPASSWORD=efe123@@ psql -U postgres -h localhost -p 5432 -c "CREATE DATABASE scheduler"

# Start PostgreSQL via Docker Compose
postgres-up:
	docker-compose up -d postgres

migrate-up:
	migrate -path migrations -database "$${DATABASE_URL:-postgres://postgres:efe123@@@localhost:5432/scheduler?sslmode=disable}" up

migrate-down:
	migrate -path migrations -database "$${DATABASE_URL:-postgres://postgres:efe123@@@localhost:5432/scheduler?sslmode=disable}" down

proto-gen:
	PATH="$$(go env GOPATH)/bin:$$PATH" protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/proto/scheduler/scheduler.proto

test:
	go test ./...

clean:
	rm -rf bin/
