FROM golang:1.23

# Install dependencies and certificates
RUN apt-get update \
    && apt-get install -y --no-install-recommends git ca-certificates \
    && update-ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# Install goose and place it at /usr/local/go/bin/goose as requested
RUN go install github.com/pressly/goose/v3/cmd/goose@latest \
    && mkdir -p /usr/local/go/bin \
    && cp /go/bin/goose /usr/local/go/bin/goose \
    && chmod +x /usr/local/go/bin/goose

# Default working directory
WORKDIR /app

# Ensure both locations are on PATH for convenience
ENV PATH="/usr/local/go/bin:/go/bin:${PATH}"


