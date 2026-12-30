ARG GO_IMAGE_VERSION=alpine

FROM --platform=$BUILDPLATFORM golang:${GO_IMAGE_VERSION} AS builder

ARG TARGETOS
ARG TARGETARCH

WORKDIR /build

COPY go.mod *.go ./
COPY cmd/ ./cmd/

RUN export CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH && \
    go build -trimpath -ldflags="-s -w" -o main . && \
    go build -trimpath -ldflags="-s -w" -o healthcheck ./cmd/healthcheck/

FROM scratch

LABEL maintainer="Scott Mathieson <scott@eingress.io>"

WORKDIR /

COPY --from=builder /build/main .
COPY --from=builder /build/healthcheck .

USER 65534:65534

EXPOSE 10101

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD ["/healthcheck"]

ENTRYPOINT ["/main"]
