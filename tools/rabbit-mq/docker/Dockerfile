FROM rabbitmq:3.8.17-alpine


### Configure TimeZone ###
# refer: https://wiki.alpinelinux.org/wiki/Setting_the_timezone
RUN apk update && apk add --no-cache tzdata && rm -rf /var/cache/apk/*
RUN cp /usr/share/zoneinfo/Asia/Seoul /etc/localtime && \
  echo "Asia/Seoul" > /etc/timezone
RUN apk del tzdata

RUN rabbitmq-plugins enable --offline rabbitmq_management

# make sure the metrics collector is re-enabled (disabled in the base image for Prometheus-style metrics by default)
RUN rm -f /etc/rabbitmq/conf.d/management_agent.disable_metrics_collector.conf

COPY ./config /etc/rabbitmq/

EXPOSE 5672 15671 15672

