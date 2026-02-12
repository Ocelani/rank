# Estágio de build
FROM golang:1.23.6 AS builder

WORKDIR /go/src/app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

ARG SERVICE_NAME=api
RUN CGO_ENABLED=0 go build -o /app/server ./cmd/${SERVICE_NAME}

# Estágio final (imagem enxuta)
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /app/server /app/server

CMD ["/app/server"]
