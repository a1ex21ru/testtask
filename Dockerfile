FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk --no-cache add bash ca-certificates

# зависимости
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o task ./cmd/app/

FROM alpine:3.21.3

WORKDIR /app

COPY --from=builder ./app/task .
COPY config.env .
COPY migrations ./migrations

EXPOSE 3000

CMD ["./task"]