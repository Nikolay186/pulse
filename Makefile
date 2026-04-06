GOBIN := $(shell go env GOPATH)/bin

proto:
	$(GOBIN)/protoc-gen-go --version || go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	$(GOBIN)/protoc-gen-go-grpc --version || go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	protoc \
		--experimental_allow_proto3_optional \
		--plugin=protoc-gen-go=$(GOBIN)/protoc-gen-go \
		--plugin=protoc-gen-go-grpc=$(GOBIN)/protoc-gen-go-grpc \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		pkg/proto/stats.proto

start-ingestion-api:
	go run ./cmd/ingestion-api/main.go

start-query-service:
	go run ./cmd/query-service/main.go

start-event-generator:
	go run ./cmd/event-generator/main.go