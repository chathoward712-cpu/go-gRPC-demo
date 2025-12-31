.PHONY: help build run-server run-client clean proto test fmt lint deps

help: ## Display this help screen
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

deps: ## Install dependencies
	@echo "Installing Go dependencies..."
	go mod download
	go mod tidy
	@echo "Installing protoc plugins..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

proto: ## Generate protobuf files
	@echo "Generating protobuf files..."
	@mkdir -p proto
	protoc --go_out=. --go_opt=paths=source_relative \
	       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
	       proto/*.proto

build: proto ## Build server and client
	@echo "Building server..."
	go build -o bin/server server/main.go
	@echo "Building client..."
	go build -o bin/client client/main.go

run-server: ## Run the gRPC server
	go run server/main.go

run-client: ## Run the gRPC client
	go run client/main.go

test: ## Run tests
	go test -v ./...

test-coverage: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

fmt: ## Format code
	go fmt ./...
	goimports -w .

lint: ## Run linters
	golangci-lint run
	go vet ./...

clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	find . -name "*.pb.go" -type f -delete

init: deps proto ## Initialize project
	@echo "Project initialized!"
