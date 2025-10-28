FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY . .

WORKDIR /src/services/linkdata-service

RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /linkdata-service .

FROM alpine:latest

WORKDIR /app

RUN apk --no-cache add ca-certificates

RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

COPY --from=builder /linkdata-service /app/linkdata-service

EXPOSE 8081

ENTRYPOINT ["/app/linkdata-service"]