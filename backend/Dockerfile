FROM golang:1.20-alpine

WORKDIR /app
COPY . .

RUN go mod init uec_backend || true
RUN go mod tidy

RUN go build -o main .

CMD ["/app/main"]
