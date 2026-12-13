include .env
export

dev:
	go run ./cmd/app

test:
	go test ./...

# Форматирование
fmt:
	go fmt ./...

# Проверка кода
vet:
	go vet ./...

check: fmt vet test
