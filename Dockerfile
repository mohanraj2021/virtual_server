FROM golang:1.23-alpine AS builder

WORKDIR /app
COPY . .
RUN go build -o virtual_server main.go

FROM alpine
COPY .env .env
COPY --from=builder /app/virtual_server .
EXPOSE 2207
CMD ["./virtual_server"]    