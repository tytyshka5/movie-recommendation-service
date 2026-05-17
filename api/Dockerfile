FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN go build -o /bin/recommendation-api ./cmd/server

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /bin/recommendation-api /bin/recommendation-api

EXPOSE 8080

CMD ["/bin/recommendation-api"]
