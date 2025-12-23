# Build stage
FROM golang:1.25-alpine AS build

WORKDIR /app

# Pre-fetch dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source
COPY . .

# Build a static Linux binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Runtime image
FROM alpine:latest

# Install CA certificates for outbound HTTPS calls
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy controller binary and configuration
COPY --from=build /app/main .
COPY --from=build /app/configuration ./configuration

EXPOSE 20250

CMD ["./main"]
