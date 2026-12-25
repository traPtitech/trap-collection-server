# syntax = docker/dockerfile:1

FROM caddy:2.11.9@sha256:ba5419d52b77fc3e52d78418342ed27f009d9d36dbae790d12a5dfbbde1b4ab7

COPY Caddyfile /etc/caddy/Caddyfile
RUN wget -O - https://github.com/traPtitech/trap-collection-admin/releases/latest/download/dist.tar.gz \
  | tar zxv -C /usr/share/caddy --strip-components=2
