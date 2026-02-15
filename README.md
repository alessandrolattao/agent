# Smartphone Agent

AI-powered shopping assistant for smartphones. Chat with an LLM that can search 1349 real smartphones, book products, and manage your bookings — all through natural conversation.

Built with Go + Vue 3 + Ollama + PostgreSQL, fully containerized with Docker Compose.

## Architecture

```
┌─────────────┐     WebSocket      ┌──────────────┐     HTTP      ┌─────────────┐
│   Vue 3 +   │◄──────────────────►│  Go Backend  │◄────────────►│   Ollama     │
│  DaisyUI 5  │   (chat + cards)   │  (net/http)  │  (tool loop) │  LLama 3.1  │
└─────────────┘                    └──────┬───────┘              └─────────────┘
                                          │
                                          │ pgx
                                          ▼
                                   ┌──────────────┐
                                   │ PostgreSQL 17 │
                                   │  1349 phones  │
                                   └──────────────┘
```

**How it works:** The frontend sends messages via WebSocket. The Go backend forwards them to Ollama with tool definitions. When Ollama calls a tool (search, book, login, etc.), the backend executes it against PostgreSQL and feeds results back to the LLM. The final response — text + structured product data — is sent to the frontend, which renders chat bubbles and product cards.

## Features

- **Natural language search** — "Find Samsung phones with at least 8GB RAM and 5000mAh battery"
- **Spec-based filters** — RAM, storage, battery, display size, chipset, OS
- **Product cards** — Scrollable cards with specs displayed alongside chat
- **Booking system** — Book phones you're interested in, view and cancel bookings
- **JWT authentication** — Login required for all operations
- **MCP server** — Model Context Protocol interface for external clients
- **Hot reload** — Air (Go) + Vite (Vue) for instant feedback during development

## Quick Start

### Prerequisites

- Docker and Docker Compose
- AMD GPU with ROCm support (optional — falls back to CPU)

### 1. Clone and start

```bash
git clone https://github.com/alessandrolattao/agent.git
cd agent
docker compose up -d
```

This starts 6 services:

| Service | Port | Description |
|---------|------|-------------|
| **frontend** | [localhost:5173](http://localhost:5173) | Vue 3 chat UI |
| **backend** | [localhost:8080](http://localhost:8080) | Go API server |
| **ollama** | [localhost:11434](http://localhost:11434) | LLM inference |
| **db** | 5432 (internal) | PostgreSQL 17 |
| **pgweb** | [localhost:8081](http://localhost:8081) | Database web UI |
| **ollama-pull** | — | Pulls llama3.1:8b on first run |

### 2. Wait for services

First run takes a few minutes to pull the LLM model (~4.7GB). Check progress:

```bash
docker compose logs -f ollama-pull
```

### 3. Open the app

Go to [http://localhost:5173](http://localhost:5173) and start chatting.

### Test credentials

| Username | Password |
|----------|----------|
| `test` | `test` |
| `test2` | `test2` |

### GPU Configuration

The docker-compose is configured for AMD ROCm GPUs. Adjust for your hardware:

**AMD GPU (current setup):**
```yaml
# docker-compose.yml — ollama service
image: ollama/ollama:rocm
devices:
  - /dev/kfd
  - /dev/dri
environment:
  - HSA_OVERRIDE_GFX_VERSION=11.0.0  # adjust for your GPU
```

**NVIDIA GPU:**
```yaml
image: ollama/ollama:latest
deploy:
  resources:
    reservations:
      devices:
        - driver: nvidia
          count: all
          capabilities: [gpu]
```

**CPU only:**
```yaml
image: ollama/ollama:latest
# remove devices, group_add, and HSA_OVERRIDE_GFX_VERSION
```

## Project Structure

```
agent/
├── backend/
│   ├── cmd/server/          # Entrypoint
│   ├── internal/
│   │   ├── agent/           # Ollama tool-calling loop
│   │   ├── api/             # WebSocket + HTTP handlers
│   │   ├── auth/            # JWT + bcrypt
│   │   ├── db/              # PostgreSQL queries
│   │   ├── mcp/             # MCP server (stdio)
│   │   └── tools/           # Business logic (login, search, book)
│   ├── data/
│   │   ├── 00-schema.sql    # Database schema
│   │   └── 01-seed.sql      # 1349 smartphones + test users
│   ├── Dockerfile
│   └── .air.toml            # Hot reload config
├── frontend/
│   ├── src/
│   │   ├── components/      # ChatWindow, ChatMessage, ChatInput, ProductCard
│   │   ├── composables/     # useChat (WebSocket)
│   │   └── App.vue
│   └── vite.config.js
└── docker-compose.yml
```

## Available Tools (LLM)

The agent exposes these tools to the LLM:

| Tool | Description |
|------|-------------|
| `login` | Authenticate with username/password |
| `search_products` | Search smartphones by name, brand, min RAM/storage/battery |
| `book_product` | Book a smartphone |
| `get_my_bookings` | List your bookings |
| `cancel_booking` | Cancel a booking |

## Tech Stack

- **Backend:** Go 1.24, pgx/v5, gorilla/websocket, golang-jwt, mcp-go
- **Frontend:** Vue 3, DaisyUI 5, Tailwind CSS, markdown-it
- **LLM:** Ollama with Llama 3.1 8B
- **Database:** PostgreSQL 17
- **Dev:** Air (Go hot reload), Vite (frontend hot reload)

## Development

Rebuild a single service:

```bash
docker compose up -d --build backend
```

Run Go linter:

```bash
cd backend && golangci-lint run ./...
```

Run tests (requires a running PostgreSQL):

```bash
TEST_DATABASE_URL="postgres://agent:agent@localhost:5432/agent?sslmode=disable" go test ./...
```

Reset database (wipes all data):

```bash
docker compose down -v && docker compose up -d
```
