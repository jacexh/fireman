.PHONY: proto build build-runner test

proto:
	protoc -I api/proto \
		--go_out=. --go_opt=module=github.com/jacexh/fireman \
		--go-grpc_out=. --go-grpc_opt=module=github.com/jacexh/fireman \
		api/proto/runner.proto

build:
	go build ./cmd/server/

build-runner:
	go build ./cmd/runner/

test:
	go test ./...
