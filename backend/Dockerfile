FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o server .

FROM alpine:3.22

WORKDIR /app

RUN adduser -D -H -s /sbin/nologin appuser \
    && mkdir -p /app/data \
    && chown -R appuser:appuser /app

COPY --from=builder /app/server /app/server

USER appuser

EXPOSE 8080

ENV PORT=8080
ENV TASKS_FILE=/app/data/tasks.json

CMD ["/app/server"]