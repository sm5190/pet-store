FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o /app/petstore-backend ./server.go
# RUN go build -o /app/seed-users ./cmd/seed

FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /app/petstore-backend /app/petstore-backend
# COPY --from=builder /app/seed-users /app/seed-users
COPY --from=builder /app/migrations /app/migrations

EXPOSE 8080

CMD ["/app/petstore-backend"]