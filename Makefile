-include .env
export

migrate-down:
	@goose -dir migrations postgres "${DATABASE_URL}" down

migrate-up:
	@goose -dir migrations postgres "${DATABASE_URL}" up

run:
	@go run ./cmd