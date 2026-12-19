# Reproducible, digest-pinned build of Ping.pub testnet explorer (L26).
# Base images are pinned to verified Docker Hub manifest digests and ping-pub/explorer
# is pinned to an exact git commit SHA (ghcr.io/ping-pub/explorer does not publish an image).

FROM node:20.19.0-alpine@sha256:8bda036ddd59ea51a23bc1a1035d3b5c614e72c01366d989f4120e8adca196d4 AS builder
ARG PING_PUB_COMMIT=afcb62317899ce25cbcef9259172ee580b07381a
RUN apk add --no-cache git
WORKDIR /src
RUN git init .   && git remote add origin https://github.com/ping-pub/explorer.git   && git fetch --depth 1 origin "${PING_PUB_COMMIT}"   && git checkout FETCH_HEAD
RUN yarn install --frozen-lockfile && yarn build

FROM nginx:1.27.4-alpine@sha256:4ff102c5d78d254a6f0da062b3cf39eaf07f01eec0927fd21e219d0af8bc0591
COPY --from=builder /src/dist /usr/share/nginx/html
EXPOSE 80
