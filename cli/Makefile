BINARY_NAME=llm-bench
VERSION ?= 0.1.0

build:
	go build -ldflags "-X main.version=$(VERSION)" -o $(BINARY_NAME) ./main.go

build-macos:
	GOOS=darwin GOARCH=arm64 go build -ldflags "-X main.version=$(VERSION)" -o $(BINARY_NAME)-darwin-arm64 ./main.go
	GOOS=darwin GOARCH=amd64 go build -ldflags "-X main.version=$(VERSION)" -o $(BINARY_NAME)-darwin-amd64 ./main.go

clean:
	rm -f $(BINARY_NAME) $(BINARY_NAME)-darwin-arm64 $(BINARY_NAME)-darwin-amd64
