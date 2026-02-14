.PHONY: build server seed frontend frontend-build dev clean test mcp lint lint-go lint-vue docker-up docker-down

# Build
build:
	go build -o bin/server ./cmd/server

mcp:
	go build -o bin/mcp ./cmd/mcp

# Run
server: build
	./bin/server

seed:
	go run ./cmd/seed

frontend:
	cd frontend && npm run dev

frontend-build:
	cd frontend && npm run build

dev:
	$(MAKE) -j2 server frontend

# Test & Lint
test:
	go test ./... -v

lint: lint-go lint-vue

lint-go:
	golangci-lint run ./...

lint-vue:
	cd frontend && npx eslint . --ext .vue,.js

lint-fix:
	golangci-lint run ./... --fix
	cd frontend && npx eslint . --ext .vue,.js --fix

# Docker
docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

docker-seed:
	docker compose exec agent ./seed

# Cleanup
clean:
	rm -rf bin/ data/agent.db
