# users-service tasks (requires just: https://github.com/casey/just)

# Сборка
build:
    go build ./...

# Тесты
test:
    go test ./...

# Локальный запуск (GRPC_PORT по умолчанию 50051)
run:
    go run ./cmd/server

# Docker-образ users-service:local
docker:
    docker build -t users-service:local .
