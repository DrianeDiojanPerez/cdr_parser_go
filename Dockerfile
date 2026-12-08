FROM golang:1.27-alpine AS base

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

FROM base AS development

RUN go install github.com/air-verse/air@v1.67.4

# The code is not copied in. The dev service mounts the project folder
# here, so air sees every edit.
CMD ["air"]

FROM base AS build

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 go build -trimpath -o /cdr_parser ./cmd/cdr_parser

FROM alpine:3 AS production

COPY --from=build /cdr_parser /usr/local/bin/cdr_parser
COPY --chmod=755 docker/parse.sh /usr/local/bin/parse

WORKDIR /data

ENTRYPOINT ["parse"]
