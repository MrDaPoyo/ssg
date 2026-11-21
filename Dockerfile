FROM golang:1.27.4-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
COPY content ./content
COPY templates ./templates
COPY static ./static
RUN go run . --build-only && test -s _dist/index.html

FROM caddy:2-alpine
COPY --from=build /app/_dist /srv
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=3s --start-period=5s \
    CMD wget -q -O /dev/null http://127.0.0.1:8080/ || exit 1
CMD ["caddy", "file-server", "--listen", ":8080", "--root", "/srv"]
