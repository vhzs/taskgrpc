FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o server ./cmd/server
RUN CGO_ENABLED=0 go build -o client ./cmd/client

FROM alpine:3.19
COPY --from=builder /app/server /usr/local/bin/
COPY --from=builder /app/client /usr/local/bin/
EXPOSE 50051
CMD ["server"]
