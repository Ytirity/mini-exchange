FROM golang:alpine AS builder

WORKDIR /app
COPY go.mod ./
COPY . .

ARG SERVICE_NAME
RUN CGO_ENABLED=0 GOOS=linux go build -o /service ./cmd/${SERVICE_NAME}

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /service /app/service
CMD ["/app/service"]
