FROM golang:1.26-alpine as builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /app/main main.go

FROM alpine:3
WORKDIR /app
COPY --from=builder /app/main .
CMD /app/main