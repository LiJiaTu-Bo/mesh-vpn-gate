FROM golang:1.23-alpine AS builder
WORKDIR /app
ENV GOPROXY=https://goproxy.cn,direct
ENV GOTOOLCHAIN=local
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /vpn-manage-server ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /vpn-manage-server /usr/local/bin/vpn-manage-server
VOLUME ["/app/data"]
EXPOSE 8080 10800
ENTRYPOINT ["/usr/local/bin/vpn-manage-server"]
