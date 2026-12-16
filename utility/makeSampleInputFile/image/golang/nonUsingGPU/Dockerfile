# -------------------------------
# BUILDER
FROM golang:1.20-alpine AS go-builder


# Configure TimeZone
# hadolint ignore=DL3008
# refer: https://wiki.alpinelinux.org/wiki/Setting_the_timezone
RUN apk update && apk add --no-cache tzdata && rm -rf /var/cache/apk/*
RUN cp /usr/share/zoneinfo/Asia/Seoul /etc/localtime && \
    echo "Asia/Seoul" > /etc/timezone
RUN apk del tzdata

ENV HOME=/home
RUN mkdir -p ${HOME}/aimsa/dataset

WORKDIR ${HOME}/aimsa

COPY ./src .

# Build the go app
RUN go mod init main
RUN go mod tidy
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -ldflags="-s -w" -o main

# --------------------------------
# RUNNING
FROM alpine

# Configure TimeZone
# hadolint ignore=DL3008
# refer: https://wiki.alpinelinux.org/wiki/Setting_the_timezone
RUN apk update && apk add --no-cache tzdata && rm -rf /var/cache/apk/*
RUN cp /usr/share/zoneinfo/Asia/Seoul /etc/localtime && \
    echo "Asia/Seoul" > /etc/timezone
# RUN apk del tzdata

# Install packages
RUN apk add --no-cache \
    bash

# Set ENV
# ENV REST_ANSWER_URL http://workload-pipeline-mng.example.com:30090/test

ENV HOME=/home
RUN mkdir -p ${HOME}/aimsa/dataset

WORKDIR ${HOME}/aimsa

# COPY --from=go-builder /home/aimsa/dummyFile .
COPY --from=go-builder /home/aimsa/main .


ENTRYPOINT ["./main"]