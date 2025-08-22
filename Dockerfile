# Build stage
FROM golang:1.21-alpine AS build

# Set environment
WORKDIR /app

# Install git for go modules
RUN apk add --no-cache git

# Copy go.mod and go.sum first to cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the code
COPY . .

# Build the binary
RUN go build -o server main.go

# Run stage
FROM alpine:latest

WORKDIR /app

# Copy the binary from build stage
COPY --from=build /app/server .

# Expose the port
EXPOSE 8080

# Environment variable for OpenAI API Key
# Should be set in your deployment platform
ENV OPENAI_API_KEY=""

# Start the server
CMD ["./server"]
