FROM golang:1.26-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /api ./cmd/api

FROM alpine:3.22
# postgresql16-client provides pg_dump for backups (must match the server's major version)
RUN apk add --no-cache ca-certificates postgresql16-client
COPY --from=build /api /api
EXPOSE 8080
CMD ["/api"]
