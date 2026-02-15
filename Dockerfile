FROM golang:1.26 AS builder

COPY go.mod ./

RUN go mod download

COPY . .

RUN go build  -o ./bin/notificator ./cmd/main.go

FROM debian:bookworm-slim

COPY --from-builder /bin/notificator /notificator

CMD ['/notificator']