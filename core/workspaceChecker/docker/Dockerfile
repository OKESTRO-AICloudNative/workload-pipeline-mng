FROM alpine:latest

# Set ENV
ARG WORKING_DIRECTORY=/workload-pipeline-mng
ARG SERVICE_NAME=workspaceChecker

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

# Set Working directory
WORKDIR ${WORKING_DIRECTORY}/${SERVICE_NAME}

# Copy a binary file to workdir
COPY ./src/input input
COPY ./src/main .

EXPOSE 19000

ENTRYPOINT ["./main"]
