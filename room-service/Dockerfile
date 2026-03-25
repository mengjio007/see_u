FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/room-service ./cmd/room

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/room-service .
COPY --from=builder /app/configs ./configs

EXPOSE 8001 9001

CMD ["./room-service", "-conf", "./configs/config.yaml"]
