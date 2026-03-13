# Build stage: compile Go binary
FROM golang:1.25.8-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum (if present)
COPY go.mod ./

# Copy backend source
COPY backend/ ./backend

# Copy frontend (for templates/static if needed at build)
COPY frontend/ ./frontend

# Build the Go binary
RUN go build -o app ./backend

# Final stage: minimal image with compiled binary  + templates
FROM alpine:3.18

WORKDIR /app

# Copy the Go binary from the builder stage
COPY --from=builder /app/app .

# Copy frontend templates and static files
COPY frontend/ ./frontend

# Run the binary
CMD ["./app"]