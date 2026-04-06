FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG SERVICE
RUN go build -o service ./cmd/${SERVICE}

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=builder /app/service .
CMD ["./service"]
