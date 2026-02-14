# Stage 1: Build frontend
FROM node:22-alpine AS frontend
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ .
RUN npm run build

# Stage 2: Build Go server
FROM golang:1.25-alpine AS backend
RUN apk add --no-cache gcc musl-dev
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /app/frontend/dist ./frontend/dist
RUN CGO_ENABLED=1 go build -o bin/server ./cmd/server
RUN CGO_ENABLED=1 go build -o bin/seed ./cmd/seed

# Stage 3: Runtime
FROM alpine:3.21
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=backend /app/bin/server ./server
COPY --from=backend /app/bin/seed ./seed
COPY --from=frontend /app/frontend/dist ./frontend/dist
COPY data/schema.sql ./data/schema.sql
COPY entrypoint.sh ./entrypoint.sh
EXPOSE 8080
ENTRYPOINT ["./entrypoint.sh"]
