# Build stage
FROM golang:alpine AS builder

WORKDIR /app

ENV GOTOOLCHAIN=auto

# Copy dependency manifests
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build clean binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/api

# Final runtime stage
FROM alpine:3.20

WORKDIR /app

# Copy compiled binary and migrations
COPY --from=builder /app/server /app/server
COPY --from=builder /app/migrations /app/migrations

EXPOSE 3000

CMD ["/app/server"]
