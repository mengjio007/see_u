.PHONY: all proto wire build run clean

SERVICE_NAME := room-service
PROTO_DIR := api/room/v1
PROTO_OUT := api/room/v1

all: proto wire build

proto:
	protoc --proto_path=./ \
		--proto_path=./third_party \
		--go_out=paths=source_relative:$(PROTO_OUT) \
		--go-grpc_out=paths=source_relative:$(PROTO_OUT) \
		--go-http_out=paths=source_relative:$(PROTO_OUT) \
		$(PROTO_DIR)/room.proto

wire:
	cd cmd/room && wire

build:
	go build -o ./bin/$(SERVICE_NAME) ./cmd/room

run:
	go run ./cmd/room -conf ./configs/config.yaml

clean:
	rm -rf ./bin
	rm -f $(PROTO_OUT)/*.pb.go
