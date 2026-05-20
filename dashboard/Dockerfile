# Stage 1: Build Frontend Assets
FROM node:20-alpine AS frontend-builder
WORKDIR /app
COPY dashboard/frontend/package.json dashboard/frontend/package-lock.json ./
RUN npm ci
COPY dashboard/frontend/src ./src
COPY dashboard/frontend/index.html dashboard/frontend/vite.config.js ./
RUN npm run build

# Stage 2: Build Go Backend
FROM golang:1.22-alpine AS backend-builder
WORKDIR /app
COPY dashboard/backend/go.mod dashboard/backend/go.sum ./
RUN go mod download
COPY dashboard/backend/*.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o dashboard-server .

# Stage 3: Final Distroless Image
FROM gcr.io/distroless/static:latest
WORKDIR /app
COPY --from=backend-builder /app/dashboard-server ./
COPY --from=frontend-builder /app/dist ./frontend/dist
EXPOSE 8080
CMD ["./dashboard-server"]
