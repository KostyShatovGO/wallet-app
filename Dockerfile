FROM golang:1.22-alpine

WORKDIR /app

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN go build -o app ./cmd/main.go

# Run as non-root for security
USER 1000:1000

CMD ["./app"]


