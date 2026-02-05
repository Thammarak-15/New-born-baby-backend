# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
# CGO_ENABLED=0 for static binary
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# Run stage
FROM alpine:latest

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/main .
# Copy config files (if needed by the app at runtime) - based on config loading, it reads config.yaml or env
# Copying config.yaml just in case, though we rely on ENV
COPY config.yaml .
# Also copy config directory if there are other assets, but looks like it's just code.

# Install basic dependencies (optional, but often useful)
RUN apk --no-cache add ca-certificates tzdata

# Set timezone
ENV TZ=Asia/Bangkok

EXPOSE 7001

CMD ["./main"]
