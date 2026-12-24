FROM golang:1.24-alpine AS builder
WORKDIR /src

COPY go.mod ./
COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o /out/devhub-api ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /out/devhub-api /app/devhub-api

EXPOSE 8080
ENTRYPOINT ["/app/devhub-api"]
