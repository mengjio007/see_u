FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/live-service ./cmd/live

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/live-service .
COPY --from=builder /app/configs ./configs

EXPOSE 8002 9002

CMD ["./live-service", "-conf", "./configs/config.yaml"]
