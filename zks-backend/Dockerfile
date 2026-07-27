# -----------------------------------------
# STAGE 1: Build the Go executable
# -----------------------------------------
FROM golang:1.26.5-alpine AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy the module files first and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the backend source code
COPY . .

# Compile the Go application
RUN go build -o zks-server .

# -----------------------------------------
# STAGE 2: Create the final, tiny image
# -----------------------------------------
FROM alpine:latest

WORKDIR /app

# Copy the compiled binary from the builder stage
COPY --from=builder /app/zks-server .

# Expose the port the backend runs on
EXPOSE 8080

# Command to run the executable
CMD ["./zks-server"]