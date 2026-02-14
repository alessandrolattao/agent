.PHONY: build server seed frontend dev clean test mcp

build:
	go build -o bin/server ./cmd/server

mcp:
	go build -o bin/mcp ./cmd/mcp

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

clean:
	rm -rf bin/ data/agent.db

test:
	go test ./... -v
