# Stage 1: Build the Go binary
FROM golang:1.24-alpine AS builder

# Set the working directory
WORKDIR /app

# Copy Go module files and download dependencies first to leverage caching
COPY sso/go.mod sso/go.sum ./

# The go.mod has a 'replace' directive pointing to ../protos.
# Inside our container, this will resolve from /app to /protos.
COPY protos/ /protos

# Download dependencies based on the module files
RUN go mod download

# Now, copy the rest of the source code
# This won't invalidate the dependency cache on every code change
COPY sso/ .

# Build the applications
# CGO_ENABLED=0 is important for creating a static binary that runs on Alpine
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/sso ./cmd/sso
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/migrator ./cmd/migrator

# Stage 2: Create the final lightweight image
FROM alpine:latest

# Install timezone data to fix 'unknown time zone' errors
RUN apk add --no-cache tzdata

# Set the working directory
WORKDIR /app

# Copy the compiled binaries from the builder stage
COPY --from=builder /app/sso /app/sso
COPY --from=builder /app/migrator /app/migrator

# Copy configuration and migrations
# These are needed at runtime
COPY --from=builder /app/config/ /app/config/
COPY --from=builder /app/migrations/ /app/migrations/

# Expose the gRPC port
EXPOSE 44044

# The command to run the application
# The config path will be provided by an environment variable in docker-compose
CMD ["/app/sso"]