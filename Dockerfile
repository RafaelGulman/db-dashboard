# Stage 1: Build
FROM golang:1.23-alpine AS builder

# Устанавливаем git (для go mod)
RUN apk add --no-cache git

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# Собираем (CGO не нужен для modernc.org/sqlite)
RUN CGO_ENABLED=0 GOOS=linux go build -a -o main ./cmd/server

# Stage 2: Run
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
COPY --from=builder /app/static ./static
RUN mkdir -p uploads

EXPOSE 8080
CMD ["./main"]