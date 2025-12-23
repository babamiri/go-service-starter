FROM golang:1.22-alpine

WORKDIR /app

RUN apk add --no-cache git
RUN go install github.com/air-verse/air@v1.52.3

EXPOSE 8090

CMD ["air", "-c", "/app/.air.toml"]
