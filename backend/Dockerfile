# Build: pure Go, no cgo (pgx is a native Go driver), so the result is a
# static binary in a tiny image.
# must be >= the "go" directive in go.mod, or the build fails outright
FROM golang:1.25-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/shelf .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates && adduser -D -u 10001 shelf
WORKDIR /app

COPY --from=build /out/shelf /app/shelf
COPY schema.sql /app/schema.sql

# PORT is injected by the host (Render sets it); main.go falls back to 8080
ENV SCHEMA_PATH=/app/schema.sql \
    SECURE_COOKIES=true

# DATABASE_URL comes from the host's environment (Neon connection string)

USER shelf
EXPOSE 8080

CMD ["/app/shelf"]
