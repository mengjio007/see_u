FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/im-service ./cmd/im

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/im-service .
COPY --from=builder /app/configs ./configs

EXPOSE 9006

CMD ["./im-service", "-conf", "./configs/config.yaml"]
