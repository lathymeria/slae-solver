FROM golang:1.26.4-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download || true
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o slae-solver .
FROM scratch
COPY --from=builder /app/slae-solver /slae-solver
COPY --from=builder /app/test-data /test-data
ENTRYPOINT ["/slae-solver"]