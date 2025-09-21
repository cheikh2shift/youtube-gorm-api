# Stage 1: Build the application binary
# We use a full Go image with Alpine for a lean build environment.
FROM golang:1.24.6-alpine AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy the go.mod and go.sum files to cache dependencies.
# This ensures that if only your code changes, the dependencies aren't re-downloaded.
COPY go.mod go.sum ./

# Download all necessary Go modules
RUN go mod download

# Copy the rest of the application source code
COPY . .

# Build the Go application.
# CGO_ENABLED=0 is essential for creating a static binary that can run on the Alpine base image
# without requiring additional libraries.
# The output binary will be named 'rest-api-example' and placed in the root directory.
RUN CGO_ENABLED=0 GOOS=linux go build -o /rest-api-example .

# Stage 2: Create the final, minimal production image
# We use the super-slim Alpine image as our final base.
FROM alpine:3.20

# Set the working directory for the final image
WORKDIR /app

# Copy the compiled binary from the 'builder' stage into the final image.
COPY --from=builder /rest-api-example /app/rest-api-example

# Copy the .env file for local development. In production, these should be set directly
# as environment variables (e.g., in Docker Compose or Kubernetes).
COPY .env /app/.env

# Expose the application's configurable port. This should match the APP_PORT in your .env file.
EXPOSE 8080

# The command to run the application.
# We use the 'exec' form to ensure that signals (like SIGTERM) are passed correctly.
CMD ["/app/rest-api-example"]
