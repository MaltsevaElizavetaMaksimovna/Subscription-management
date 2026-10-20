# syntax=docker/dockerfile:1
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
 && addgroup -S -g 10001 app && adduser -S -u 10001 -G app app
COPY --from=build /out/api /out/migrate /app/
USER 10001:10001
WORKDIR /app
EXPOSE 8080
# Миграции — отдельной командой, не на каждом старте:
#   docker run --rm --env-file .env <image> /app/migrate up
ENTRYPOINT ["/app/api"]
