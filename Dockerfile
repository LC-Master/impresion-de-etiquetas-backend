FROM golang:alpine AS builder

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    GOTOOLCHAIN=auto

WORKDIR /src

RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/server .

FROM alpine:3.21 AS production

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -g 10001 -S appgroup \
    && adduser -u 10001 -S -D -H -G appgroup -s /sbin/nologin appuser \
    && mkdir -p /app/logs \
    && chown -R 10001:10001 /app

ENV TZ=America/Caracas \
    PORT=8000

WORKDIR /app

COPY --from=builder --chown=10001:10001 /out/server /app/server

USER 10001:10001

EXPOSE 8000

ENTRYPOINT ["/app/server"]
