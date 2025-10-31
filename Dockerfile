FROM golang:1.23 AS builder
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o order-service main.go

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=builder /app/order-service .
COPY web ./web
EXPOSE 8080
CMD ["./order-service"]
