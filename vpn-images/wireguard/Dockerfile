FROM alpine:3.20
RUN apk add --no-cache wireguard-tools iptables iproute2 bash && \
    apk add --no-cache --repository=https://dl-cdn.alpinelinux.org/alpine/edge/testing microsocks
COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh
EXPOSE 1080
ENTRYPOINT ["/entrypoint.sh"]
