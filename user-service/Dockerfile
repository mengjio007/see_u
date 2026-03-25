FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/user-service ./cmd/user

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/user-service .
COPY --from=builder /app/configs ./configs

EXPOSE 8000 9000

CMD ["./user-service", "-conf", "./configs/config.yaml"]
