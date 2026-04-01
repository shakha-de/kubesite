# Build stage
FROM golang:1.26.1-alpine3.23 AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy go mod files and download dependencies
COPY go.mod ./
# (Usually we'd copy go.sum and run go mod download, but since there are no external deps, this is fine)
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the Go application securely without cgo
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final minimal stage
FROM alpine:latest

# Add ca-certificates in case we ever need to make outgoing HTTPS requests
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the pre-built binary file from the previous stage
COPY --from=builder /app/main .

# Expose port (default in main.go)
EXPOSE 8080

# Command to run the executable
CMD ["./main"]
