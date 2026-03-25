# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache gcc musl-dev

# Download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the static binary
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server/main.go

# Final stage
FROM alpine:latest

WORKDIR /app

# Install necessary runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Copy binary from builder
COPY --from=builder /app/server /app/server

# Copy data and migrations
COPY campaigns.json /app/campaigns.json
COPY migrations /app/migrations
# Copy GeoIP DB if it exists (wildcard to avoid failure if file is missing)
COPY GeoLite2-Country.mmdb* /app/

# Set environment variables (defaults)
ENV SERVER_PORT=3000
ENV SERVER_HOST=0.0.0.0
ENV CAMPAIGNS_JSON_PATH=campaigns.json
ENV LOG_FORMAT=json

EXPOSE 3000

CMD ["./server"]
