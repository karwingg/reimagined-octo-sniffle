FROM golang:1.24-alpine

WORKDIR /src

COPY main.go go.sum go.mod ./

RUN go build -o /app

RUN adduser -D appuser

RUN chown appuser /app

USER appuser

ENTRYPOINT ["/app"]
