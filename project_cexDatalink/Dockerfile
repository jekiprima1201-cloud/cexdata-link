# Build Stage
FROM golang:alpine AS builder

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o ingestor ./cmd

# Final Stage
FROM alpine:latest

# Add ca-certificates for secure WebSocket connections
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy the pre-built binary file from the previous stage
COPY --from=builder /app/ingestor .

# Command to run the executable
CMD ["./ingestor"]
