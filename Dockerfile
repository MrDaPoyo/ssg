FROM golang:1.27.4-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
COPY content ./content
COPY templates ./templates
COPY static ./static
RUN go run . --build-only && test -s _dist/index.html
# static binary used to serve the site + status server.
RUN CGO_ENABLED=0 go build -o cms .

FROM alpine:3
WORKDIR /app
COPY --from=build /app/cms ./
COPY content ./content
COPY templates ./templates
COPY static ./static
RUN adduser -D cms && chown -R cms:cms /app
USER cms
ENV HOST=0.0.0.0
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=3s --start-period=5s \
    CMD wget -q -O /dev/null http://127.0.0.1:8080/ || exit 1
# requires PASSWORD_HASH at runtime (env var or mounted .env). mount a volume on
# /app/status.txt (or the file itself) to persist status updates.
CMD ["./cms", "--serve", "--port", "8080"]
