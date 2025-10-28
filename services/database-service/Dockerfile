# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY services/database-service/go.mod services/database-service/go.sum ./

COPY pkg/ ./pkg/

RUN sed -i 's|=> ../../pkg/models|=> ./pkg/models|' go.mod

RUN go mod download

COPY services/database-service/ ./services/database-service/

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./services/database-service/main.go


FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/server .


EXPOSE 4001

CMD ["/app/server"]

