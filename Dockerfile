FROM golang:1.24.3 AS builder

WORKDIR /src

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Tidy dependencies (ensures go.mod and go.sum are up to date)
RUN go mod tidy

# Build static binaries
RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags '-extldflags "-static"' -o main ./cmd/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags '-extldflags "-static"' -o migrate ./cmd/migrate/main.go

FROM alpine:latest

# ca-certificates: outbound HTTPS to the subgraphs
# curl: Heroku needs it inside the image to stream release-phase logs
RUN apk --no-cache add ca-certificates curl

# Deliberately not /root: Heroku runs the image as a random non-root user,
# which cannot read /root (mode 0700).
WORKDIR /app

COPY --from=builder /src/main /src/migrate ./
COPY config.json ./config.json
RUN chmod -R a+rX /app && chmod a+x /app/main /app/migrate

# For local runs only; Heroku ignores EXPOSE and injects $PORT instead.
EXPOSE 8080

# cd keeps the relative config.json lookup working regardless of how Heroku invokes it
CMD ["/bin/sh", "-c", "cd /app && exec ./main"]
