# Use a Go base image
FROM golang:1.24.4

# Set the working directory
WORKDIR /app

# Copy go.mod and go.sum
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the entire project
COPY . .

# Build the application
RUN go build -o worker cmd/worker/main.go
RUN go build -o starter cmd/starter/main.go
