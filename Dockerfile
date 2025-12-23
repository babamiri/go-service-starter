FROM golang:1.22 AS dev
WORKDIR /app

RUN go install github.com/air-verse/air@v1.52.3

COPY go.mod ./
RUN go mod download

EXPOSE 8090
CMD ["air", "-c", "air.toml"]

FROM golang:1.22 AS build
WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/app .

FROM gcr.io/distroless/static-debian12 AS prod
WORKDIR /

COPY --from=build /out/app /app
EXPOSE 8090
USER nonroot:nonroot
ENTRYPOINT ["/app"]
