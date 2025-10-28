FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY . .

RUN go work sync

WORKDIR /src/api-gateway

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /api-gateway .

FROM alpine:latest

WORKDIR /app

RUN apk --no-cache add ca-certificates

RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

COPY --from=builder /api-gateway /app/api-gateway

EXPOSE 8080

ENTRYPOINT ["/app/api-gateway"]
