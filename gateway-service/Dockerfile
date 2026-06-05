FROM golang:1.26-alpine AS builder
WORKDIR /build
COPY go.mod ./
RUN go mod download || true
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -o app .

FROM alpine:3.20
RUN mkdir -p /app/logs
WORKDIR /app
COPY --from=builder /build/app .
EXPOSE 8000
CMD ["./app"]
