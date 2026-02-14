# Agent - AI Chat Assistant with MCP Tools

**Date:** 2026-02-14
**Status:** Approved

## Overview

An AI chat agent powered by Ollama (Llama 3.1 8B) with a Go backend that serves as both HTTP/WebSocket server for the Vue frontend and MCP server for external clients. The agent can authenticate users, search products, and book products through natural conversation.

## Architecture

```
┌─────────────┐     WebSocket      ┌──────────────────────────┐     REST      ┌─────────┐
│   Vue UI    │◄──────────────────►│      Go Server           │◄────────────►│  Ollama │
│  (chat)     │   /api/chat/ws     │                          │  /api/chat    │ llama3.1│
└─────────────┘                    │  ┌────────────────────┐  │               └─────────┘
                                   │  │   Tool Engine       │  │
                                   │  │  - login() → JWT    │  │
                                   │  │  - search()         │  │
                                   │  │  - book()           │  │
                                   │  └────────┬───────────┘  │
                                   │           │              │
                                   │  ┌────────▼───────────┐  │
                                   │  │     SQLite DB       │  │
                                   │  │  - users            │  │
                                   │  │  - products         │  │
                                   │  │  - bookings         │  │
                                   │  └────────────────────┘  │
                                   │                          │
                                   │  MCP Server (stdio/SSE)  │
                                   │  (external interface)    │
                                   └──────────────────────────┘
```

### Request flow

1. User types in Vue chat
2. WebSocket sends message to Go server
3. Server calls Ollama `/api/chat` with message + 3 tool definitions
4. If Ollama responds with text → stream to UI via WebSocket
5. If Ollama responds with `tool_calls` → execute tool internally → send result to Ollama → back to step 4
6. JWT from login is kept in session memory and injected automatically into subsequent tool calls

## Project Structure

```
agent/
├── cmd/server/          # main.go - entrypoint
├── internal/
│   ├── api/             # HTTP/WebSocket handlers
│   ├── agent/           # Ollama orchestration + tool calling loop
│   ├── tools/           # Tool implementations (login, search, book)
│   ├── db/              # SQLite repository
│   ├── auth/            # JWT generation/validation
│   └── mcp/             # MCP server interface (external clients)
├── frontend/            # Vue 3 + Vite + DaisyUI
├── data/
│   └── seed.sql         # Initial data (user + products)
├── go.mod
├── go.sum
└── Makefile
```

## Database Schema

```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    full_name TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE products (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT,
    category TEXT NOT NULL,
    price REAL NOT NULL,
    stock INTEGER NOT NULL DEFAULT 0,
    image_url TEXT
);

CREATE TABLE bookings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id),
    product_id INTEGER NOT NULL REFERENCES products(id),
    note TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, product_id)
);
```

### Seed data

- 1 user: `test` / `test` (password hashed with bcrypt)
- ~50 realistic products across mixed categories (electronics, home, sports, etc.)

## Tool Definitions

### `login`

Authenticates a user. Returns JWT token on success.

Parameters:
- `username` (string, required)
- `password` (string, required)

Returns: `{ "token": "eyJ...", "user": "test" }` or error.

### `search_products`

Searches products by name or category. **Requires valid JWT.**

Parameters:
- `query` (string, optional) - search by name
- `category` (string, optional) - filter by category

Returns: list of matching products, or 401 if not authenticated.

### `book_product`

Books a product to show interest. **Requires valid JWT.**

Parameters:
- `product_id` (number, required)
- `note` (string, optional)

Returns: booking confirmation, or 401 if not authenticated.

## Auth Flow

- JWT stored in server-side session after successful login
- Orchestrator automatically injects token into `search_products` and `book_product` calls
- The model does NOT pass the token explicitly - the orchestrator handles it behind the scenes
- If token is missing, tools return "You need to login first"

Session state:
```
Session {
    messages: []       // conversation history for Ollama
    jwt_token: string  // saved after login
    user_id: int       // extracted from JWT
}
```

## Frontend

Vue 3 + Vite + DaisyUI + Tailwind CSS.

Components:
- `App.vue` - main layout
- `ChatWindow.vue` - message list with scroll
- `ChatMessage.vue` - single message (user/assistant), renders markdown
- `ChatInput.vue` - input + send button

Features:
- WebSocket for real-time streaming responses
- Token-by-token streaming from Ollama
- No auth state in the UI - backend/model handles everything
- Markdown rendering in assistant messages

## Tech Stack

### Go server
- `mark3labs/mcp-go` - MCP server SDK
- `mattn/go-sqlite3` - SQLite driver
- `golang-jwt/jwt/v5` - JWT handling
- `gorilla/websocket` - WebSocket
- `golang.org/x/crypto/bcrypt` - password hashing

### Frontend
- Vue 3 + Composition API
- Vite
- DaisyUI + Tailwind CSS
- `markdown-it` for rendering markdown

### Infrastructure
- Ollama with `llama3.1:8b`
- SQLite local file (`data/agent.db`)
- Makefile for build/run/seed

### Commands
```bash
make seed       # create DB + insert test user and products
make server     # build and start Go server
make frontend   # start Vue dev server
make dev        # everything together
```
