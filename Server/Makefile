.PHONY: build run swagger test clean

build:
	go build -o bin/server.exe ./cmd/server/

run:
	go run ./cmd/server/

swagger:
	swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal

test:
	go test ./... -v -cover

clean:
	rm -rf bin/ docs/
