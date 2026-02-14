# Stage 1: Build frontend
FROM node:22-alpine AS frontend
WORKDIR /build/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ .
RUN npm run build

# Stage 2: Build Go server
FROM golang:1.25-alpine AS backend
RUN apk add --no-cache gcc musl-dev
WORKDIR /build
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ .
COPY --from=frontend /build/frontend/dist ./frontend/dist
RUN CGO_ENABLED=1 go build -o bin/server ./cmd/server
RUN CGO_ENABLED=1 go build -o bin/seed ./cmd/seed

# Stage 3: Runtime
FROM alpine:3.21
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=backend /build/bin/server ./server
COPY --from=backend /build/bin/seed ./seed
COPY --from=frontend /build/frontend/dist ./frontend/dist
COPY backend/data/schema.sql ./data/schema.sql
COPY backend/entrypoint.sh ./entrypoint.sh
EXPOSE 8080
ENTRYPOINT ["./entrypoint.sh"]
