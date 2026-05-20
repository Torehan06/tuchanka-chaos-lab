# Stage 1: Build
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy the source code files
COPY go.mod main.go ./

# Run go mod tidy and build statically linked binary
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /bin/backend .

# Stage 2: Final minimal image
FROM gcr.io/distroless/static:latest

# Copy binary from builder stage
COPY --from=builder /bin/backend /backend

# Expose port
EXPOSE 3001

# Set entrypoint
ENTRYPOINT ["/backend"]
