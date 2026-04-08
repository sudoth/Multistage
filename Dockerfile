FROM golang:1.26.1-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -o app ./cmd/server


FROM alpine:3.20

WORKDIR /app

RUN addgroup -S appgroup && \
    adduser -S appuser -G appgroup

COPY --from=builder /app/app /app/app

USER appuser

ENV APP_HOST=0.0.0.0
ENV APP_PORT=8080
ENV APP_NAME=go-lab-app
ENV APP_VERSION=dev

CMD ["./app"]
