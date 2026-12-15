# ---- Build ----------------------------------------------------------------
FROM golang:1.26-alpine AS builder

WORKDIR /src

# Dependencies first: this layer is cached as long as go.mod / go.sum don't change.
COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/server

# ---- Run ------------------------------------------------------------------
FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -u 10001 app

WORKDIR /app
COPY --from=builder /out/api /app/api

# Never run as root inside the container.
USER app

EXPOSE 8080
ENTRYPOINT ["/app/api"]
