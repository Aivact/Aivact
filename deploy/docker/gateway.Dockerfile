# Remove the upstream low-port file capability: this gateway listens on 8443
# and runs with all capabilities dropped and no-new-privileges enabled.
FROM caddy:2.11.7-alpine@sha256:d8542f48d34a9cf4e4c11a478865229840e87e4c96ea3f439101f31a5d35f75f
RUN setcap -r /usr/bin/caddy
USER 10001:10001
