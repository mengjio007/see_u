FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/danmaku-service ./cmd/danmaku

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/danmaku-service .
COPY --from=builder /app/configs ./configs

EXPOSE 9003

CMD ["./danmaku-service", "-conf", "./configs/config.yaml"]
