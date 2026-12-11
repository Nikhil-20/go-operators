FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY main.go .
RUN go mod init go-simulator-ambient && go mod tidy && CGO_ENABLED=0 go build -o /go-simulator-ambient main.go

FROM alpine:3.19
COPY --from=builder /go-simulator-ambient /go-simulator-ambient
ENTRYPOINT ["/go-simulator-ambient"]