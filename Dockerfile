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
FROM ubuntu:latest

# Install ca-certificates if needed
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/evm-fuzzer .

# Copy solc binary
COPY --from=builder /app/solc .

# Copy contracts directory
COPY --from=builder /app/contracts ./contracts

# Make solc executable
RUN chmod +x ./solc

# Set entrypoint
ENTRYPOINT ["./evm-fuzzer"]