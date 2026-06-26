.PHONY: build build-linux build-darwin build-windows build-all run swagger test clean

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

DOCS ?= 0

SWAGGER_TARGET :=
BUILD_TAGS := -tags noswagger
ifeq ($(DOCS),1)
	SWAGGER_TARGET := swagger
	BUILD_TAGS :=
endif

build: $(SWAGGER_TARGET)
	@echo "Building for $(GOOS)/$(GOARCH)..."
	@go build $(BUILD_TAGS) -o $(TARGET) ./cmd/server/

build-nobin: $(SWAGGER_TARGET)
	@echo "Building for $(GOOS)/$(GOARCH) to Server directory..."
	@go build $(BUILD_TAGS) -o ./$(APP_NAME)$(BIN_EXT) ./cmd/server/

build-linux: $(SWAGGER_TARGET)
	GOOS=linux GOARCH=amd64 go build $(BUILD_TAGS) -o $(BUILD_DIR)/$(APP_NAME)-linux-amd64 ./cmd/server/

build-darwin: $(SWAGGER_TARGET)
	GOOS=darwin GOARCH=amd64 go build $(BUILD_TAGS) -o $(BUILD_DIR)/$(APP_NAME)-darwin-amd64 ./cmd/server/

build-windows: $(SWAGGER_TARGET)
	GOOS=windows GOARCH=amd64 go build $(BUILD_TAGS) -o $(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe ./cmd/server/

build-all: $(SWAGGER_TARGET) build-linux build-darwin build-windows
	@echo "All platforms built."

run:
	go run ./cmd/server/

swagger:
	go run github.com/swaggo/swag/cmd/swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal

test:
	go test ./... -v -cover

clean:
	rm -rf $(BUILD_DIR)/ docs/
