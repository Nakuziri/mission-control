FROM golang:1.27-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o bin/mission-control ./cmd/server/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/bin/mission-control .
EXPOSE 8080
ENTRYPOINT ["./mission-control"]
