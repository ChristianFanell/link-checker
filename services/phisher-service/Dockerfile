FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY . .

# fixar beroenden i monorepot
RUN go work sync

WORKDIR /src/services/phisher-service

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /phisher-service .

# --- Final Stage ---
FROM alpine:latest

WORKDIR /app

RUN apk --no-cache add ca-certificates

RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

COPY --from=builder /phisher-service /app/phisher-service


EXPOSE 3001

ENTRYPOINT ["/app/phisher-service"]
