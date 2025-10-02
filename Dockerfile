# Stage 1: Build the application
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum to download dependencies first
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the application
# CGO_ENABLED=0 is important for creating a static binary that can run in a minimal image
# -o /app/server specifies the output file name
RUN CGO_ENABLED=0 go build -o /app/server ./cmd/api

# Stage 2: Create the final image
FROM alpine:latest

WORKDIR /app

# Copy the built binary from the builder stage
COPY --from=builder /app/server .

# Copy the configuration file
COPY ./configs/config.yaml ./configs/config.yaml

# Expose the port the application will run on (assuming 8080, adjust if necessary)
EXPOSE 8080

# Command to run the application
CMD ["./server"]
