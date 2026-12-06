# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM node:26-trixie-slim@sha256:0266f6c9d930c7e62881a56f737231ea23fc02b0e96703da0784a09032f71389 AS widget
WORKDIR /src/widget
COPY widget/package.json widget/pnpm-lock.yaml widget/pnpm-workspace.yaml ./
RUN npm install --global pnpm@12.6.0 && pnpm install --frozen-lockfile
COPY widget/ ./
RUN pnpm run build

FROM --platform=$BUILDPLATFORM node:26-trixie-slim@sha256:0266f6c9d930c7e62881a56f737231ea23fc02b0e96703da0784a09032f71389 AS dashboard
WORKDIR /src/dashboard
COPY dashboard/package.json dashboard/pnpm-lock.yaml dashboard/pnpm-workspace.yaml ./
RUN npm install --global pnpm@12.6.0 && pnpm install --frozen-lockfile
COPY dashboard/ ./
# The preview runs the widget's own source.
COPY widget/src/ ../widget/src/
RUN pnpm run build

# go-sqlite3 is C code, so the server needs cgo. The Debian release must match
# the one of the final image because of the C library. Built on the machine's
# own architecture; for the other one a cross compiler does the work, which is
# much faster than emulating it.
FROM --platform=$BUILDPLATFORM golang:1.27.4-trixie@sha256:0265811751813d84b20ece57dc7af6c2f9832595c5e8dc3d138f05aca9f9bf28 AS server
ARG TARGETARCH
# The version of the program, "dev" without one. The image workflow passes the tag.
ARG VERSION=dev
RUN set -eu; \
    if [ "$TARGETARCH" != "$(go env GOHOSTARCH)" ]; then \
      case "$TARGETARCH" in \
        arm64) packages="gcc-aarch64-linux-gnu libc6-dev-arm64-cross" ;; \
        amd64) packages="gcc-x86-64-linux-gnu libc6-dev-amd64-cross" ;; \
        *) echo "unsupported architecture $TARGETARCH" >&2; exit 1 ;; \
      esac; \
      apt-get update; apt-get install -y --no-install-recommends $packages; \
    fi
WORKDIR /src/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
COPY --from=widget /src/server/internal/widgetjs/dist/widget.js internal/widgetjs/dist/
COPY --from=dashboard /src/server/internal/dashboardui/dist/ internal/dashboardui/dist/
RUN set -eu; \
    if [ "$TARGETARCH" != "$(go env GOHOSTARCH)" ]; then \
      case "$TARGETARCH" in arm64) export CC=aarch64-linux-gnu-gcc ;; amd64) export CC=x86_64-linux-gnu-gcc ;; esac; \
    fi; \
    CGO_ENABLED=1 GOARCH="$TARGETARCH" go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/leaveword ./cmd/leaveword; \
    mkdir /out/data

FROM gcr.io/distroless/base-debian13:nonroot@sha256:b829eafe301110cc1d4e506c54a34d3bec972934911e26c10cbd2900f85ab252
COPY --from=server /out/leaveword /usr/local/bin/leaveword
# The licences of what is built in ask that their text goes with the program.
COPY THIRD_PARTY_NOTICES.md /usr/share/doc/leaveword/THIRD_PARTY_NOTICES.md
COPY LICENSE NOTICE /usr/share/doc/leaveword/
LABEL org.opencontainers.image.licenses="Apache-2.0"
# A new named volume takes over the owner of this directory.
COPY --from=server --chown=nonroot:nonroot /out/data /data
ENV DATABASE_PATH=/data/leaveword.db LISTEN_ADDR=0.0.0.0:8080
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["leaveword"]
CMD ["serve"]
