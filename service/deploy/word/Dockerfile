FROM golang:1.24.4-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o app main.go

FROM alpine:3.18

WORKDIR /root/

COPY --from=builder /app/app .
COPY config.yml .

EXPOSE 8080

CMD ["./app"]

# docker build -f deploy/word/Dockerfile -t word-service .
# docker run -p 8080:8080 word-service