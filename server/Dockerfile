# syntax=docker/dockerfile:1
# Material AWS Nuke web app: the browser interface, aws-nuke and the AWS CLI v2 in one image.
# Build from the repository root:  docker buildx build -f server/Dockerfile --platform linux/amd64,linux/arm64 .

# aws-nuke, cross-compiled on the build machine for the target platform.
FROM --platform=$BUILDPLATFORM golang:1.26-bookworm AS nuke
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY main.go ./
COPY pkg ./pkg
COPY resources ./resources
COPY mocks ./mocks
ARG APP_VERSION=0.0.0
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    mkdir -p /out && CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X 'github.com/ekristen/aws-nuke/v3/pkg/common.SUMMARY=server-$APP_VERSION'" -o /out/aws-nuke .

# AWS CLI v2 from the official installer for the target architecture.
FROM node:22-bookworm-slim AS awscli
ARG TARGETARCH
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl unzip && rm -rf /var/lib/apt/lists/*
RUN set -eu; a=x86_64; [ "$TARGETARCH" = "arm64" ] && a=aarch64; \
    curl -fsSL "https://awscli.amazonaws.com/awscli-exe-linux-$a.zip" -o /tmp/awscliv2.zip; \
    unzip -q /tmp/awscliv2.zip -d /tmp; \
    /tmp/aws/install --install-dir /opt/aws-cli --bin-dir /opt/aws-cli/bin; \
    /opt/aws-cli/bin/aws --version

FROM node:22-bookworm-slim
ARG APP_VERSION=0.0.0
LABEL org.opencontainers.image.title="Material AWS Nuke server" \
      org.opencontainers.image.description="Web interface for aws-nuke with guided AWS sign-in, dry runs and confirmations" \
      org.opencontainers.image.source="https://github.com/Ding-Ding-Projects/material-aws-nuke" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="$APP_VERSION"
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates less groff-base && rm -rf /var/lib/apt/lists/* \
 && useradd --system --uid 10001 --home-dir /data/home --shell /usr/sbin/nologin app \
 && mkdir -p /data/home && chown -R app:app /data
COPY --from=awscli /opt/aws-cli /opt/aws-cli
COPY --from=nuke --chmod=755 /out/aws-nuke /usr/local/bin/aws-nuke
WORKDIR /opt/material-aws-nuke
COPY desktop/package.json ./
COPY desktop/src ./src
COPY desktop/data ./data
# Sign-ins, settings and run history live on the /data volume, so they survive image updates.
ENV PATH="/opt/aws-cli/bin:$PATH" \
    HOME=/data/home \
    DATA_DIR=/data/app \
    PORT=8740 \
    HOST=0.0.0.0 \
    APP_VERSION=$APP_VERSION \
    MATERIAL_AWS_NUKE_BIN=/usr/local/bin/aws-nuke \
    MATERIAL_AWS_CLI=/opt/aws-cli/bin/aws \
    NODE_ENV=production
USER app
VOLUME ["/data"]
EXPOSE 8740
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD ["node", "-e", "require('http').get('http://127.0.0.1:'+(process.env.PORT||8740)+'/',r=>process.exit(r.statusCode<500?0:1)).on('error',()=>process.exit(1))"]
CMD ["node", "src/server/web.js"]
