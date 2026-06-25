NAME=ip-geo
BUILD_DIR=$(shell pwd)/build
MAIN_DIR=$(shell pwd)/

all: clean linux-amd64 darwin-amd64 darwin-arm64

clean:
	rm -rf $(BUILD_DIR)

linux-amd64:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(NAME)-linux-amd64 $(MAIN_DIR)

darwin-amd64:
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(NAME)-darwin-amd64 $(MAIN_DIR)

darwin-arm64:
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o $(BUILD_DIR)/$(NAME)-darwin-arm64 $(MAIN_DIR)
