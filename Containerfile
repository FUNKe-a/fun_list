FROM docker.io/library/alpine:3.24

RUN apk add --no-cache openssl
LABEL org.opencontainers.image.source=https://github.com/FUNKe-a/fun_list
LABEL org.opencontainers.image.description="A self hosted media rating solution"

COPY release/ /app

VOLUME ["/app/data"]
ENV PORT=6969

WORKDIR /app
ENTRYPOINT ["/bin/sh", "-c", "[ -f data/keys/private.pem ] || openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out data/keys/private.pem; exec /app/fun_list"]
