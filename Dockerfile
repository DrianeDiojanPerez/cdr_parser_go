FROM golang:1.27-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 go build -trimpath -o /cdr_parser ./cmd/cdr_parser

FROM alpine:3

COPY --from=build /cdr_parser /usr/local/bin/cdr_parser
COPY --chmod=755 docker/parse.sh /usr/local/bin/parse

WORKDIR /data

ENTRYPOINT ["parse"]
