FROM golang:1.23

WORKDIR /app

RUN apt-get update && apt-get install -y git

COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY . .

RUN go build -o sub-aggregator ./cmd

COPY wait-for-it.sh .
RUN chmod +x wait-for-it.sh

CMD ["./wait-for-it.sh", "postgres:5432", "--", "./sub-aggregator"]