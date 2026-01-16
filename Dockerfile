# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN go build -o evm-fuzzer ./cmd/evm-fuzzer

# Runtime stage
FROM alpine:latest

# Install ca-certificates if needed, but probably not for this app
RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/evm-fuzzer .

# Copy solc binary
COPY --from=builder /app/solc .

# Copy contracts directory
COPY --from=builder /app/contracts ./contracts

# Make solc executable
RUN chmod +x ./solc

# Default command
CMD ["./evm-fuzzer"]