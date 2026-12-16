FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY config ./config
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s" \
    -o datecast \
    ./cmd/datecast

FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

RUN mkdir -p /app/config

WORKDIR /app

COPY --from=builder /app/datecast .

COPY --from=builder /app/config ./config

RUN chown -R appuser:appgroup /app

USER appuser

EXPOSE 8080

CMD ["./datecast"]
