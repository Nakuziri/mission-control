FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod tidy
RUN go mod download
COPY . .
RUN go build -o mission-control ./cmd/server/main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/mission-control .
EXPOSE 8080
ENTRYPOINT ["./mission-control"]
