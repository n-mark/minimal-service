FROM --platform=linux/amd64 golang:1.25 AS builder

WORKDIR /app

COPY go.mod ./
COPY main.go ./

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o minimal-service .

FROM --platform=linux/amd64 alpine:latest

WORKDIR /app

COPY --from=builder /app/minimal-service .

EXPOSE 8000

CMD ["./minimal-service"]