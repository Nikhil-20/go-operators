FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY main.go .
RUN go mod init go-simulator && CGO_ENABLED=0 go build -o /go-simulator main.go

FROM alpine:3.19
COPY --from=builder /go-simulator /go-simulator
ENTRYPOINT ["/go-simulator"]