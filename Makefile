.PHONY: dev build run tidy


dev:
	@echo "→ http://localhost:8080" && go run ./cmd/server


build:
	go build -o bin/server ./cmd/server


run: build
	./bin/server


tidy:
	go mod tidy