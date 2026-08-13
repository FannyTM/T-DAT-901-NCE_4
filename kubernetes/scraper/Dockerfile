## Builder image ##
FROM golang:bookworm AS builder

WORKDIR /app

COPY ./app .

# Build app
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o scrapper /app/server.go

## Prod image ##
FROM alpine:latest

# Installing chromium
RUN apk update && apk add --no-cache \
    wget \
    chromium \
    chromium-chromedriver

# Install Google Chrome Stable
RUN wget -q -O /tmp/google-chrome-stable_current_amd64.deb \
    https://dl.google.com/linux/direct/google-chrome-stable_current_amd64.deb && \
    apk add --no-cache --virtual .build-deps \
    dpkg && \
    dpkg -i /tmp/google-chrome-stable_current_amd64.deb || true && \
    apk del .build-deps && \
    rm -rf /tmp/google-chrome-stable_current_amd64.deb && \
    rm -rf /var/cache/apk/*

# Copy app from builder
COPY --from=builder /app/scrapper /scrapper

ENTRYPOINT ["/scrapper"]