FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /scheduler ./cmd/scheduler

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /scheduler .
COPY configs/config.yaml ./configs/
COPY migrations ./migrations

EXPOSE 50051

ENTRYPOINT ["./scheduler"]
