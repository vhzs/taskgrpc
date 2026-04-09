# TaskGRPC

gRPC сервис для управления задачами с CLI клиентом.

## Стек

- Go 1.22+
- gRPC + Protocol Buffers
- PostgreSQL
- pgx
- Docker Compose

## Запуск сервера

```bash
docker-compose up --build
```

## CLI клиент

```bash
# добавить задачу
go run ./cmd/client add "Купить молоко" "2 литра"

# список задач
go run ./cmd/client list
go run ./cmd/client list todo

# посмотреть задачу
go run ./cmd/client get 1

# обновить статус
go run ./cmd/client status 1 in_progress
go run ./cmd/client status 1 done

# удалить
go run ./cmd/client delete 1
```

## Генерация protobuf

```bash
protoc --go_out=. --go-grpc_out=. \
  --go_opt=paths=source_relative \
  --go-grpc_opt=paths=source_relative \
  proto/tasks.proto
```

## Структура

```
taskgrpc/
├── cmd/
│   ├── server/main.go   — gRPC сервер
│   └── client/main.go   — CLI клиент
├── internal/
│   ├── server.go        — реализация gRPC сервиса
│   └── storage/tasks.go — работа с PostgreSQL
├── proto/
│   ├── tasks.proto      — описание сервиса
│   ├── tasks.pb.go      — сгенерированный код
│   └── tasks_grpc.pb.go
├── migrations/
├── docker-compose.yml
└── Dockerfile
```
