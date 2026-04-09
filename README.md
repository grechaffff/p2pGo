# P2P Node Registry Service

HTTP-сервис для регистрации публичных ключей P2P-узлов и поиска ключей других пользователей.

## Структура проекта

```
├── cmd/server/
│   ├── main.go              # Точка входа, graceful shutdown
│   └── main_test.go         # Интеграционные тесты (PostgreSQL)
├── internal/
│   ├── handler/
│   │   ├── handler.go       # HTTP-обработчики (POST /nodes, GET /nodes/{user_id})
│   │   └── handler_test.go  # Unit-тесты с mock-хранилищем
│   ├── model/
│   │   ├── model.go         # Структуры данных (request/response)
│   │   ├── validate.go      # Валидация входных данных
│   │   └── validate_test.go # Тесты валидации
│   └── storage/
│       ├── store.go         # Интерфейс Store
│       └── postgres.go      # Реализация PostgreSQL (database/sql + lib/pq)
├── Dockerfile               # Multi-stage build
├── docker-compose.yml       # app + postgres
└── README.md
```

## Запуск

```bash
docker-compose up --build
```

Сервис будет доступен на `http://localhost:8080`.

## API

### `POST /nodes` — Зарегистрировать/обновить узел

```bash
curl -X POST http://localhost:8080/nodes \
  -H "Content-Type: application/json" \
  -d '{"user_id":"@alice:example.com","device_id":"DEVICE1","public_key":"abc123xyz456"}'
```

### `GET /nodes/{user_id}` — Получить ключи пользователя

```bash
curl http://localhost:8080/nodes/%40alice%3Aexample.com
```

## Конфигурация

| Переменная     | Описание          | По умолчанию |
|----------------|-------------------|--------------|
| `DATABASE_URL` | DSN для PostgreSQL | обязательная |
| `LISTEN_ADDR`  | Адрес сервера      | `:8080`      |

## Тесты

```bash
# Unit-тесты (без БД)
go test ./internal/...

# Все тесты (требуется PostgreSQL)
DATABASE_URL="postgres://..." go test -v ./...
```

## Технологии

- Go 1.21+, стандартный `net/http`
- PostgreSQL 16, `database/sql` + `lib/pq`
- Docker, Docker Compose
