FROM golang:1.25.3-alpine AS builder

WORKDIR /app
COPY . .

RUN go mod download
RUN go build -o notes-api ./cmd/server

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/notes-api .
EXPOSE 8080
CMD ["./notes-api"]
