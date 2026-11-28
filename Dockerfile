# pin stage to host arch (it then runs once) because go cross-compiles
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build

ARG TARGETOS
ARG TARGETARCH
ARG VERSION=0.0.0

ENV CGO_ENABLED=0

WORKDIR /build

COPY . .

RUN go run -mod=vendor ./internal/gzassets/pack && \
    GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} go build \
      -mod=vendor -trimpath -buildvcs=false -tags gzassets \
      -ldflags "-X main.revision=${VERSION} -s -w" \
      -o /build/recall ./cmd/recall

#------------------------------------------------------------------------------

FROM alpine:3.22

LABEL org.opencontainers.image.source="https://github.com/aleksey925/recall"
LABEL org.opencontainers.image.description="flashcards with spaced repetition for words of any language"
LABEL org.opencontainers.image.licenses="MIT"

RUN apk add --no-cache ca-certificates tzdata wget && \
    adduser -s /bin/sh -D -u 1001 app && \
    mkdir -p /data && chown -R app:app /data

ENV TZ=UTC

COPY --from=build /build/recall /opt/app/recall

WORKDIR /opt/app
USER app

VOLUME /data
EXPOSE 7373

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --quiet --spider --tries=1 http://127.0.0.1:7373/ping || exit 1

ENTRYPOINT ["/opt/app/recall"]
CMD ["serve"]
