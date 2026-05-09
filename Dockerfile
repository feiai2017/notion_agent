FROM golang:1.22-alpine AS builder

WORKDIR /src

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/notion-agent-server ./cmd/server

FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata \
	&& addgroup -S app \
	&& adduser -S app -G app

COPY --from=builder /out/notion-agent-server /app/notion-agent-server

RUN mkdir -p /app/logs && chown -R app:app /app

USER app

EXPOSE 8080

CMD ["/app/notion-agent-server"]
