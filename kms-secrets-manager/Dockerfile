FROM golang:1.24-alpine

WORKDIR /src

COPY . .

RUN go build -o /bin/app .

ENTRYPOINT ["/bin/app"]
