# ---------- build ----------
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server

# ---------- runtime ----------
FROM alpine:3.19

RUN apk add --no-cache ca-certificates
COPY --from=builder /app/server /usr/local/bin/server

ENTRYPOINT ["server"]
