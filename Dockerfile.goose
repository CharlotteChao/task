FROM golang:1.22

WORKDIR /go/app
COPY migrations /go/app/migrations

RUN go install github.com/pressly/goose/v3/cmd/goose@v3.18.0

ENTRYPOINT ["goose"]