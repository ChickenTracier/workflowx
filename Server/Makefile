.PHONY: build build-linux build-darwin build-windows run swagger test clean

APP_NAME := server
BUILD_DIR := bin

GOOS ?= $(shell go env GOOS)
GOARCH ?= $(shell go env GOARCH)

ifeq ($(GOOS),windows)
	BIN_EXT := .exe
else
	BIN_EXT :=
endif

TARGET := $(BUILD_DIR)/$(APP_NAME)$(BIN_EXT)

build:
	@echo "Building for $(GOOS)/$(GOARCH)..."
	@go build -o $(TARGET) ./cmd/server/

build-linux:
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(APP_NAME)-linux-amd64 ./cmd/server/

build-darwin:
	GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(APP_NAME)-darwin-amd64 ./cmd/server/

build-windows:
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe ./cmd/server/

build-all: build-linux build-darwin build-windows
	@echo "All platforms built."

run:
	go run ./cmd/server/

swagger:
	swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal

test:
	go test ./... -v -cover

clean:
	rm -rf $(BUILD_DIR)/ docs/
