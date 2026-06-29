# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /server ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -o /admin ./cmd/admin

# Run stage
FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app

COPY --from=builder /server .
COPY --from=builder /admin .
COPY configs/config.yaml ./configs/config.yaml
COPY web/ ./web/

EXPOSE 8080 8081

CMD ["./server"]
