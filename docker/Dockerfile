# BUILDER STATEMENTS
#
# These will be deleted at the end.
#
FROM golang:1.27.4-alpine AS builder

COPY . /opt/test-source-service
WORKDIR /opt/test-source-service

ARG VERSION=latest

ENV LANG=en_US.UTF-8
ENV LANGUAGE=en_US:en
ENV LC_ALL=en_US.UTF-8

RUN apk add --no-cache --virtual webstuff ca-certificates \
    curl \
    git \
    && go mod download -x \
    && go mod vendor \
    && apk del webstuff

RUN GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -mod=vendor -ldflags '-s -w' -o /usr/local/bin/app cmd/main.go

#
# ACTUAL IMAGE
#
FROM alpine:3.25.0

RUN apk --no-cache add ca-certificates

COPY --from=builder /usr/local/bin/app /usr/local/bin/app

EXPOSE 8080

CMD ["/usr/local/bin/app", "-a", "api", "-c", "/api-config.yaml"]
