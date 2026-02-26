# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git

# Copy go mod and sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o scheduler ./cmd/server/main.go

# Final stage
FROM alpine:3.19

WORKDIR /root/

# Copy the binary from the builder stage
COPY --from=builder /app/scheduler .

# Expose port
EXPOSE 8080

# Environment variables
ENV APP_ENV=production
ENV LOG_LEVEL=info

# Run the application
CMD ["./scheduler"]
