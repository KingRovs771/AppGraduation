# Stage 1: Build stage
FROM golang:1.25-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Copy dependency files and download
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire source code
COPY . .

# Build a statically linked binary for alpine
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o main .

# Stage 2: Final minimal runtime stage
FROM alpine:3.20

# Add ca-certificates for potential HTTPS outbound requests
RUN apk --no-cache add ca-certificates tzdata

# Set timezone (WIB - Western Indonesian Time is GMT+7)
ENV TZ=Asia/Jakarta

WORKDIR /app

# Copy compiled binary from build stage
COPY --from=builder /app/main .

# Copy assets and views directories
COPY --from=builder /app/views ./views
COPY --from=builder /app/static ./static

# Ensure directories for file uploads and default images exist with correct permissions
RUN mkdir -p ./static/uploads ./static/img && chmod 755 ./static/uploads ./static/img

# Expose port
EXPOSE 8080

# Run the app
CMD ["./main"]
