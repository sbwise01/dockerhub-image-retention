# No functional change; retrigger PR CI on the cluster ARC runner.
FROM golang:1.24-alpine3.21 AS build
ARG VERSION=dev
COPY . /build/
WORKDIR /build
RUN go mod download && go build -ldflags "-X main.version=${VERSION}" -o dockerhub-image-retention

FROM alpine:3.21
ARG user=dhir
ARG group=dhir
ARG uid=1000
ARG gid=1000
USER root
WORKDIR /app
COPY --from=build /build/dockerhub-image-retention /app/dockerhub-image-retention
COPY container-entrypoint.sh /app/container-entrypoint.sh
RUN apk update && apk --no-cache add bash ca-certificates && \
    addgroup -g ${gid} ${group} && adduser -h /app -u ${uid} -G ${group} -s /bin/bash -D ${user} && \
    chown ${user}:${group} /app/dockerhub-image-retention /app/container-entrypoint.sh && \
    chmod +x /app/dockerhub-image-retention /app/container-entrypoint.sh
USER ${user}
ENTRYPOINT ["/app/container-entrypoint.sh"]
