# Stage 1: builder
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o server .

# Stage 2: runtime
FROM alpine:3.19
RUN adduser -D appuser
COPY --from=builder /app/server /server
USER appuser
EXPOSE 8000
CMD ["/server"]
