# Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go module files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o todoist-mcp-server ./cmd/server

# Runtime stage
FROM alpine:latest

# Install runtime dependencies and create non-root user
RUN apk --no-cache add ca-certificates tzdata curl && \
    adduser -D -g '' appuser

# Create app directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/todoist-mcp-server .

# Set ownership to non-root user
RUN chown appuser:appuser /app/todoist-mcp-server

# Switch to non-root user
USER appuser

# Health check (simple echo since MCP uses stdio)
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD echo '{"jsonrpc":"2.0","id":1,"method":"ping"}' | /app/todoist-mcp-server | grep -q '"result"'

# Set entrypoint
ENTRYPOINT ["/app/todoist-mcp-server"]