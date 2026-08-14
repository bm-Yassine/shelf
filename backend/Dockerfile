# Build: pure Go, no cgo (pgx is a native Go driver), so the result is a
# static binary in a tiny image.
FROM golang:1.23-alpine AS build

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

ENV SCHEMA_PATH=/app/schema.sql \
    SECURE_COOKIES=true \
    PORT=8080

# DATABASE_URL comes from the host's environment (Neon connection string)

USER shelf
EXPOSE 8080

CMD ["/app/shelf"]
