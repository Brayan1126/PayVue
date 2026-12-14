# Build stage: el driver SQLite es Go puro, así que no hace falta gcc (CGO_ENABLED=0).
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Las pruebas deben pasar para que la imagen se construya.
RUN CGO_ENABLED=0 go test ./... && \
    CGO_ENABLED=0 GOOS=linux go build -o /app/bin/server ./cmd/server

# Runtime stage
FROM alpine:3.20

RUN apk add --no-cache ca-certificates wget

WORKDIR /app
COPY --from=builder /app/bin/server /app/server
RUN mkdir -p /app/uploads /app/data

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

CMD ["./server"]
