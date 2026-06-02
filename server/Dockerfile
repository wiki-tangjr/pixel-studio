FROM golang:1.26-alpine AS builder

WORKDIR /src
RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/image-site-api ./cmd/api

FROM alpine:3.22

WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S app && adduser -S app -G app && \
    mkdir -p /app/data /app/uploads /app/generated && \
    chown -R app:app /app

COPY --from=builder /out/image-site-api /app/image-site-api

USER app
EXPOSE 8081

ENTRYPOINT ["/app/image-site-api"]
