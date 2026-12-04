FROM docker.io/library/alpine:3.14

RUN apk add --no-cache openssl
LABEL org.opencontainers.image.source="https://github.com/FUNKe-a/fun_list"

COPY release/ /app
RUN openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out /app/keys/private.pem

VOLUME ["/app/data"]
ENV PORT=6969

WORKDIR /app
ENTRYPOINT ["/app/fun_list"]
