include .env
export

dev:
	go run ./cmd/app

migrate-up:
	goose -dir ./migrations postgres "${DATABASE_URL}" up

test:
	go test ./...

# Форматирование
fmt:
	go fmt ./...

# Проверка кода
vet:
	go vet ./...

check: fmt vet test
