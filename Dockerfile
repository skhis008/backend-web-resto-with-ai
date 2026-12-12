# --- Tahap 1: Build Binary Go + SQLite (CGO) ---
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache build-base sqlite-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -o server .

# --- Tahap 2: Runtime Image Minimalis ---
FROM alpine:latest

RUN apk add --no-cache sqlite-libs ca-certificates tzdata

WORKDIR /app
RUN mkdir -p /app/data

COPY --from=builder /app/server .

EXPOSE 8080

CMD ["./server"]