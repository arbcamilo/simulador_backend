FROM golang:1.24-alpine as builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o simulador ./cmd/simulador

FROM alpine:3.18
WORKDIR /app
COPY --from=builder /app/simulador ./simulador
COPY ./migrations ./migrations
EXPOSE 8080
CMD ["./simulador"]
