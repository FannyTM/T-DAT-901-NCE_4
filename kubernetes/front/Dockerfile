## Builder image ##
FROM node:20-alpine AS builder

WORKDIR /app

COPY ./app .

# Install dependencies
RUN npm i

# Build app
RUN npm run build

## Prod image ##
FROM alpine:latest
# FROM node:20-alpine

WORKDIR /app

RUN apk add --no-cache nodejs npm

RUN npm install -g serve

COPY --from=builder /app/dist .

CMD ["serve", "-s", ".", "-l", "5173"]
