.PHONY: all proto wire build run clean

# Variables
SERVICE_NAME := user-service
PROTO_DIR := api/user/v1
PROTO_OUT := api/user/v1

all: proto wire build

proto:
	protoc --proto_path=./ \
		--proto_path=./third_party \
		--go_out=paths=source_relative:$(PROTO_OUT) \
		--go-grpc_out=paths=source_relative:$(PROTO_OUT) \
		--go-http_out=paths=source_relative:$(PROTO_OUT) \
		$(PROTO_DIR)/user.proto

wire:
	cd cmd/user && wire

build:
	go build -o ./bin/$(SERVICE_NAME) ./cmd/user

run:
	go run ./cmd/user -conf ./configs/config.yaml

clean:
	rm -rf ./bin
	rm -f $(PROTO_OUT)/*.pb.go
