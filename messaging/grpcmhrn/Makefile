install-grpc:
	go install google.golang.org/grpc@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

gen-proto:
	protoc \
	        --go_out=./v1 \
	        --go-grpc_out=./v1 \
	        v1/notifier.proto

go-test:
	go test -count=1 -coverprofile=coverage.out -timeout=30s ./...
	go tool cover -html=coverage.out -o coverage.html

go-bench:
	go test -run=none -count=1 -benchtime=1000x -benchmem -bench=. ./
