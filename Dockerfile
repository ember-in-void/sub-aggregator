FROM golang:1.23-alpine as builder
WORKDIR /app
COPY . .
RUN go mod download

# Собираем бинарник
RUN go build -o sub-aggregator ./cmd

FROM golang:1.23-alpine
WORKDIR /app
COPY --from=builder /app/sub-aggregator .
CMD ["./sub-aggregator"]