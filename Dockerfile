# Stage 1 Build Goauth
FROM golang:1.27 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /goauth ./cmd/api

# Stage 2 Run Goauth

FROM alpine:3.22
WORKDIR /app
COPY --from=builder /goauth /app/goauth
EXPOSE 8080
CMD ["/app/goauth"]