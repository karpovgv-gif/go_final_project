FROM golang:1.25.4-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /my_app .

FROM alpine:latest

WORKDIR /app

COPY --from=builder /my_app /app/my_app
COPY --from=builder /app/web /app/web
COPY scheduler.db /app/scheduler.db

EXPOSE 7540

CMD ["/app/my_app"]