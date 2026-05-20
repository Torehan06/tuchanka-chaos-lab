# Stage 1: Build
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy the go.mod file
COPY go.mod ./

# Download dependencies
RUN go mod download

# Copy source code
COPY main.go ./

# Build statically linked binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /bin/frontend .

# Stage 2: Final minimal image
FROM gcr.io/distroless/static:latest

# Copy binary from builder stage
COPY --from=builder /bin/frontend /frontend

# Expose port
EXPOSE 3000

# Set entrypoint
ENTRYPOINT ["/frontend"]
